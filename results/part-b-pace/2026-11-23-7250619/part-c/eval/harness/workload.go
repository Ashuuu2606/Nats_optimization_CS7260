package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

// Traffic subjects are svc.g<group>.s<n>, 32 groups, so one subscriber per
// group wildcard (svc.gN.*) receives each message exactly once.
const groups = 32

func svcSubject(n int) string { return "svc.g" + strconv.Itoa(n%groups) + ".s" + strconv.Itoa(n) }

// startReqRep starts responders in one queue group on every service subject
// and requesters that each keep one request outstanding. With the default
// (new) request style nats.go has one _INBOX.<id>.* subscription per
// connection and every reply goes to a subject that never recurs.
func startReqRep(url string, wg *sync.WaitGroup, lat *latencies) {
	for range *responders {
		rc := connect(url)
		for i := range *services {
			sub, err := rc.QueueSubscribe(svcSubject(i), "svc", func(m *nats.Msg) { m.Respond(m.Data) })
			if err != nil {
				fatalf("responder subscribe: %v", err)
			}
			sub.SetPendingLimits(-1, -1)
		}
		rc.Flush()
	}
	var opts []nats.Option
	if *oldReq {
		opts = append(opts, nats.UseOldRequestStyle())
	}
	for c := range *conns {
		nc := connect(url, opts...)
		for k := range *inflight {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r := rand.New(rand.NewSource(int64(c*1000 + k)))
				var mine []time.Duration
				for !stop.Load() {
					subj := svcSubject(r.Intn(*services))
					t0 := time.Now()
					_, err := nc.Request(subj, payload, *reqTimeout)
					d := time.Since(t0)
					if err != nil {
						cnt.reqErr.Add(1)
						continue
					}
					cnt.reqs.Add(1)
					if measuring.Load() {
						mine = append(mine, d)
					}
				}
				lat.add(mine)
			}()
		}
	}
}

var pubConns []*nats.Conn

// startSubscribers starts -subs connections that together cover every
// traffic subject once.
func startSubscribers(url string) {
	h := func(*nats.Msg) { cnt.recv.Add(1) }
	for i := range *subs {
		sc := connect(url)
		var pats []string
		if *subs == 1 {
			pats = []string{"svc.>"}
		} else {
			for g := i; g < groups; g += *subs {
				pats = append(pats, "svc.g"+strconv.Itoa(g)+".*")
			}
		}
		if i == 0 && *onetime > 0 {
			pats = append(pats, "_INBOX.>")
		}
		for _, p := range pats {
			sub, err := sc.Subscribe(p, h)
			if err != nil {
				fatalf("subscribe: %v", err)
			}
			sub.SetPendingLimits(-1, -1)
		}
		sc.Flush()
	}
}

// startPub starts publishers sending to a fixed pool of subjects or to new
// ones.
func startPub(url string, wg *sync.WaitGroup) {
	poolS := make([]string, *pool)
	for i := range poolS {
		poolS[i] = svcSubject(i)
	}
	for c := range *conns {
		nc := connect(url)
		pubConns = append(pubConns, nc)
		wg.Add(1)
		go func() {
			defer wg.Done()
			// The shared counter is updated in batches: one atomic add per
			// message from every publisher would cost the client more than
			// the server's match.
			const batch = 256
			r := rand.New(rand.NewSource(int64(c + 100)))
			start, n, pending := time.Now(), 0, int64(0)
			for !stop.Load() {
				if *rate > 0 && n >= int(time.Since(start).Seconds()*float64(*rate)) {
					time.Sleep(200 * time.Microsecond)
					continue
				}
				var subj string
				newSubjects := *pool == 0 || (*phase > 0 && phaseB.Load())
				switch {
				case *onetime > 0 && hostile() && r.Float64() < *onetime:
					subj = "_INBOX." + strconv.Itoa(c) + "." + strconv.Itoa(n)
				case newSubjects:
					subj = "svc.unique." + strconv.Itoa(c) + "." + strconv.Itoa(n)
				default:
					subj = poolS[r.Intn(*pool)]
				}
				nc.Publish(subj, payload)
				n++
				if pending++; pending == batch {
					cnt.pubs.Add(pending)
					pending = 0
				}
			}
			cnt.pubs.Add(pending)
			nc.Flush()
		}()
	}
}

// drainDelivery waits for subscribers or consumers to receive everything
// published and returns how many messages never arrived. Every subject is
// covered exactly once, so any shortfall is a lost message. For js, a
// publish that timed out may still have been stored, so only acknowledged
// publishes are expected.
func drainDelivery() int64 {
	var want func() int64
	switch {
	case (*traffic == "pub" || *traffic == "mqtt") && *subs > 0:
		want = cnt.pubs.Load
	case *traffic == "js" && *consumers > 0:
		want = cnt.reqs.Load
	default:
		return 0
	}
	for _, nc := range pubConns {
		nc.Flush()
	}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) && cnt.recv.Load() < want() {
		time.Sleep(10 * time.Millisecond)
	}
	return max(0, want()-cnt.recv.Load())
}

// paced calls fn rate times per second until stop, catching up after short
// stalls but not by more than one second of work. With -phase it pauses in
// phase A.
func paced(rate int, fn func()) {
	pacedIf(rate, hostile, fn)
}

func pacedIf(rate int, on func() bool, fn func()) {
	start, n := time.Now(), 0
	for !stop.Load() {
		if !on() {
			time.Sleep(time.Millisecond)
			start, n = time.Now(), 0
			continue
		}
		due := int(time.Since(start).Seconds() * float64(rate))
		if due-n > rate {
			start, n = time.Now(), 0
			continue
		}
		if n >= due {
			time.Sleep(200 * time.Microsecond)
			continue
		}
		fn()
		n++
	}
}

func startChurn(url, addr string, wg *sync.WaitGroup) {
	if *wchurn > 0 {
		// Each wildcard insert or removal makes stock scan the whole cache.
		nc := connect(url)
		wg.Add(1)
		go func() {
			defer wg.Done()
			i := 0
			paced(*wchurn, func() {
				pat := "churn.c" + strconv.Itoa(i) + ".*"
				if *wchurnMatch {
					pat = "svc.g" + strconv.Itoa(i%groups) + ".*"
				}
				if s, err := nc.SubscribeSync(pat); err == nil {
					s.Unsubscribe()
					cnt.wchurn.Add(1)
				}
				i++
				backpressure(nc)
			})
		}()
	}
	if *lchurn > 0 {
		// Each literal change advances the generation, discarding every
		// client's private result cache.
		nc := connect(url)
		wg.Add(1)
		go func() {
			defer wg.Done()
			i := 0
			pacedIf(*lchurn, func() bool { return *phaseLiteralAlways || *phase == 0 || !phaseB.Load() }, func() {
				if s, err := nc.SubscribeSync("churn.l" + strconv.Itoa(i)); err == nil {
					s.Unsubscribe()
					cnt.lchurn.Add(1)
				}
				i++
				backpressure(nc)
			})
		}()
	}
	if *cchurn > 0 {
		// Short-lived clients like request-style or MQTT clients: each
		// disconnect removes its subscriptions in one batch, which clears the
		// whole cache in stock.
		const workers = 8
		var seq atomic.Int64
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				paced(max(1, *cchurn/workers), func() {
					if err := shortClient(addr, seq.Add(1)); err != nil {
						cnt.cchurnErr.Add(1)
						return
					}
					cnt.cchurn.Add(1)
				})
			}()
		}
	}
}

// backpressure waits while more than 64 KiB of churn protocol is buffered
// in the client. Churn connections used to Flush every 64 changes, which
// waits a full round trip; under a saturated server that capped churn at
// 3.5k to 6k pairs/s instead of the requested 10k. The rate the server
// actually applied is reported as sub_changes_per_s.
func backpressure(nc *nats.Conn) {
	for {
		b, err := nc.Buffered()
		if err != nil || b < 64<<10 || stop.Load() {
			return
		}
		time.Sleep(100 * time.Microsecond)
	}
}

func shortClient(addr string, id int64) error {
	rc, err := dialRaw(addr)
	if err != nil {
		return err
	}
	defer rc.close()
	if err := rc.write(fmt.Sprintf("SUB _INBOX.cc%d.* 1\r\nSUB cc.l%d 2\r\nPING\r\n", id, id)); err != nil {
		return err
	}
	_, err = rc.untilPong(time.Now().Add(5*time.Second), "")
	return err
}
