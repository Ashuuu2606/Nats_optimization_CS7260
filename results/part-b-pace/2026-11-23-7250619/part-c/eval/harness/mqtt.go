package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
	"net"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// startMQTT starts -conns MQTT device connections publishing to svc/gN/sM
// (NATS subjects svc.gN.sM, delivered to the -subs NATS subscribers) and
// optional session churn: devices that connect with a clean session,
// subscribe cmd/<id>/# (two NATS subscriptions, cmd.<id> and cmd.<id>.>),
// and disconnect, so each disconnect removes a wildcard in one batch.
func startMQTT(addr string, wg *sync.WaitGroup, lat *latencies) {
	for c := range *conns {
		m, err := mqttDial(addr, "dev"+strconv.Itoa(c))
		if err != nil {
			fatalf("mqtt connect: %v", err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer m.close()
			r := rand.New(rand.NewSource(int64(c + 200)))
			var mine []time.Duration
			start, n := time.Now(), 0
			for !stop.Load() {
				if *mqttQoS == 0 && *rate > 0 && n >= int(time.Since(start).Seconds()*float64(*rate)) {
					m.w.Flush()
					time.Sleep(200 * time.Microsecond)
					continue
				}
				k := r.Intn(1 << 30) // -pool 0: every topic new
				if *pool > 0 && !(*phase > 0 && phaseB.Load()) {
					k = r.Intn(*pool)
				}
				topic := "svc/g" + strconv.Itoa(k%groups) + "/s" + strconv.Itoa(k)
				t0 := time.Now()
				if err := m.publish(topic, payload, byte(*mqttQoS)); err != nil {
					cnt.reqErr.Add(1)
					fmt.Fprintf(os.Stderr, "mqtt publish: %v\n", err)
					return
				}
				cnt.pubs.Add(1)
				n++
				if *mqttQoS == 1 {
					cnt.reqs.Add(1)
					if measuring.Load() {
						mine = append(mine, time.Since(t0))
					}
				} else if n%64 == 0 {
					m.w.Flush()
				}
			}
			m.w.Flush()
			lat.add(mine)
		}()
	}
	if *mqttChurn > 0 {
		const workers = 8
		var seq atomic.Int64
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				paced(max(1, *mqttChurn/workers), func() {
					if err := mqttSession(addr, seq.Add(1)); err != nil {
						cnt.cchurnErr.Add(1)
						return
					}
					cnt.cchurn.Add(1)
				})
			}()
		}
	}
}

func mqttSession(addr string, id int64) error {
	m, err := mqttDial(addr, "sess"+strconv.FormatInt(id, 10))
	if err != nil {
		return err
	}
	defer m.close()
	if err := m.subscribe("cmd/"+strconv.FormatInt(id, 10)+"/#", 0); err != nil {
		return err
	}
	m.packet(0xE0, nil) // DISCONNECT
	return m.w.Flush()
}

// mqttConn is a minimal MQTT 3.1.1 client: clean session, QoS 0 and 1
// publish, subscribe, disconnect.
type mqttConn struct {
	c   net.Conn
	r   *bufio.Reader
	w   *bufio.Writer
	pid uint16
}

func mqttDial(addr, clientID string) (*mqttConn, error) {
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return nil, err
	}
	m := &mqttConn{c: c, r: bufio.NewReader(c), w: bufio.NewWriterSize(c, 32<<10)}
	// Protocol "MQTT" level 4, clean session, keep-alive off.
	body := []byte{0, 4, 'M', 'Q', 'T', 'T', 4, 0x02, 0, 0}
	m.packet(0x10, append(body, mqttString(clientID)...))
	if err := m.w.Flush(); err != nil {
		c.Close()
		return nil, err
	}
	typ, b, err := m.read()
	if err != nil || typ != 0x20 || len(b) != 2 || b[1] != 0 {
		c.Close()
		return nil, fmt.Errorf("CONNACK %#x %v %v", typ, b, err)
	}
	return m, nil
}

func (m *mqttConn) close() { m.c.Close() }

func (m *mqttConn) nextID() []byte {
	if m.pid++; m.pid == 0 {
		m.pid = 1
	}
	return []byte{byte(m.pid >> 8), byte(m.pid)}
}

// publish sends a message; with QoS 1 it waits for the PUBACK.
func (m *mqttConn) publish(topic string, payload []byte, qos byte) error {
	body := mqttString(topic)
	if qos == 1 {
		body = append(body, m.nextID()...)
	}
	m.packet(0x30|qos<<1, append(body, payload...))
	if qos == 0 {
		return nil
	}
	if err := m.w.Flush(); err != nil {
		return err
	}
	return m.await(0x40)
}

func (m *mqttConn) subscribe(filter string, qos byte) error {
	body := append(m.nextID(), mqttString(filter)...)
	m.packet(0x82, append(body, qos))
	if err := m.w.Flush(); err != nil {
		return err
	}
	return m.await(0x90)
}

// await reads packets until one of type typ, skipping anything else.
func (m *mqttConn) await(typ byte) error {
	for {
		t, _, err := m.read()
		if err != nil {
			return err
		}
		if t == typ {
			return nil
		}
	}
}

func (m *mqttConn) packet(header byte, body []byte) {
	m.w.WriteByte(header)
	n := len(body)
	for {
		b := byte(n % 128)
		if n /= 128; n > 0 {
			b |= 0x80
		}
		m.w.WriteByte(b)
		if n == 0 {
			break
		}
	}
	m.w.Write(body)
}

func (m *mqttConn) read() (byte, []byte, error) {
	m.c.SetReadDeadline(time.Now().Add(5 * time.Second))
	h, err := m.r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	n, mult := 0, 1
	for {
		b, err := m.r.ReadByte()
		if err != nil {
			return 0, nil, err
		}
		n += int(b&0x7f) * mult
		if b&0x80 == 0 {
			break
		}
		mult *= 128
	}
	body := make([]byte, n)
	_, err = io.ReadFull(m.r, body)
	return h & 0xf0, body, err
}

func mqttString(s string) []byte {
	return append([]byte{byte(len(s) >> 8), byte(len(s))}, s...)
}
