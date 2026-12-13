package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

// probeStats counts stale-result checks. Any missed or stale delivery breaks
// the project's correctness rule.
type probeStats struct {
	iters, missed, stale, errors atomic.Int64
}

// probe checks, while the workload runs, that a publisher's messages follow
// subscription changes made by another client. Each iteration:
//
//  1. publishes subject S twice with no subscriber, so its empty result is
//     cached (twice, so admission control stores it too);
//  2. subscribes pattern P matching S (literal, * or >) on a raw connection
//     and waits for the server's PONG, so the SUB has been applied;
//  3. publishes S and a sentinel; exactly one message on P must arrive before
//     the sentinel, otherwise a stale empty result was used;
//  4. unsubscribes P and waits for PONG;
//  5. publishes S and a sentinel; nothing on P may arrive before the
//     sentinel, otherwise a stale non-empty result was used.
//
// The subscriber uses the raw protocol because nats.go silently drops
// messages for subscriptions it has removed, which would hide step 5.
func probe(addr string, pub *nats.Conn, rate int, st *probeStats) {
	rc, err := dialRaw(addr)
	if err != nil {
		fatalf("probe: %v", err)
	}
	defer rc.close()
	if err := rc.write("SUB probe.sentinel 1\r\nPING\r\n"); err != nil {
		fatalf("probe: %v", err)
	}
	if _, err := rc.untilPong(time.Now().Add(5*time.Second), ""); err != nil {
		fatalf("probe: %v", err)
	}
	i := 0
	fail := func(err error) {
		st.errors.Add(1)
		fmt.Fprintf(os.Stderr, "probe iteration %d: %v\n", i, err)
	}
	pacedIf(rate, func() bool { return true }, func() {
		defer func() { i++ }()
		subj := "probe.p" + strconv.Itoa(i) + ".x"
		pat := [...]string{subj, "probe.p" + strconv.Itoa(i) + ".*", "probe.p" + strconv.Itoa(i) + ".>"}[i%3]
		sid := strconv.Itoa(i + 2)
		dl := func() time.Time { return time.Now().Add(5 * time.Second) }

		pub.Publish(subj, nil)
		pub.Publish(subj, nil)
		if err := pub.Flush(); err != nil {
			fail(err)
			return
		}
		if err := rc.write("SUB " + pat + " " + sid + "\r\nPING\r\n"); err != nil {
			fail(err)
			return
		}
		if n, err := rc.untilPong(dl(), sid); err != nil || n != 0 {
			fail(fmt.Errorf("before subscribe: %d messages, %v", n, err))
			return
		}
		pub.Publish(subj, []byte("in"))
		pub.Publish("probe.sentinel", nil)
		pub.Flush()
		n, err := rc.untilSentinel(dl(), sid)
		if err != nil {
			fail(err)
			return
		}
		if stopping.Load() {
			return
		}
		if n != 1 {
			st.missed.Add(1)
			fmt.Fprintf(os.Stderr, "probe iteration %d: %s on %s got %d messages after subscribe, want 1\n", i, subj, pat, n)
		}
		if err := rc.write("UNSUB " + sid + "\r\nPING\r\n"); err != nil {
			fail(err)
			return
		}
		if _, err := rc.untilPong(dl(), sid); err != nil {
			fail(err)
			return
		}
		pub.Publish(subj, []byte("out"))
		pub.Publish("probe.sentinel", nil)
		pub.Flush()
		if n, err = rc.untilSentinel(dl(), sid); err != nil {
			fail(err)
			return
		}
		if stopping.Load() {
			return
		}
		if n != 0 {
			st.stale.Add(1)
			fmt.Fprintf(os.Stderr, "probe iteration %d: %s on %s got %d messages after unsubscribe, want 0\n", i, subj, pat, n)
		}
		st.iters.Add(1)
	})
}

// raw is a minimal NATS protocol client.
type raw struct {
	c net.Conn
	r *bufio.Reader
}

func dialRaw(addr string) (*raw, error) {
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return nil, err
	}
	rc := &raw{c: c, r: bufio.NewReader(c)}
	rc.c.SetReadDeadline(time.Now().Add(5 * time.Second))
	if line, err := rc.r.ReadString('\n'); err != nil || !strings.HasPrefix(line, "INFO") {
		c.Close()
		return nil, fmt.Errorf("no INFO: %q %v", line, err)
	}
	if err := rc.write("CONNECT {\"verbose\":false,\"pedantic\":false,\"protocol\":1}\r\nPING\r\n"); err != nil {
		c.Close()
		return nil, err
	}
	if _, err := rc.untilPong(time.Now().Add(5*time.Second), ""); err != nil {
		c.Close()
		return nil, err
	}
	return rc, nil
}

func (rc *raw) close() { rc.c.Close() }

func (rc *raw) write(s string) error {
	rc.c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := io.WriteString(rc.c, s)
	return err
}

func (rc *raw) untilPong(deadline time.Time, sid string) (int, error) {
	return rc.until(deadline, sid, func(op, msid string) bool { return op == "PONG" })
}

func (rc *raw) untilSentinel(deadline time.Time, sid string) (int, error) {
	return rc.until(deadline, sid, func(op, msid string) bool { return op == "MSG" && msid == "1" })
}

// until reads protocol lines until done returns true and returns how many
// messages arrived for sid on the way.
func (rc *raw) until(deadline time.Time, sid string, done func(op, sid string) bool) (int, error) {
	rc.c.SetReadDeadline(deadline)
	n := 0
	for {
		line, err := rc.r.ReadString('\n')
		if err != nil {
			return n, err
		}
		line = strings.TrimRight(line, "\r\n")
		op, msid := line, ""
		switch {
		case strings.HasPrefix(line, "MSG "):
			f := strings.Fields(line)
			size, err := strconv.Atoi(f[len(f)-1])
			if err != nil {
				return n, fmt.Errorf("bad MSG line %q", line)
			}
			if _, err := io.CopyN(io.Discard, rc.r, int64(size)+2); err != nil {
				return n, err
			}
			op, msid = "MSG", f[2]
			if msid == sid {
				n++
			}
		case line == "PING":
			if err := rc.write("PONG\r\n"); err != nil {
				return n, err
			}
		case strings.HasPrefix(line, "-ERR"):
			return n, fmt.Errorf("server: %s", line)
		}
		if done(op, msid) {
			return n, nil
		}
	}
}
