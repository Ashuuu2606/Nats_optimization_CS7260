// CS7260 end-to-end load generator for sublist cache experiments.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

var (
	url     = flag.String("url", "nats://127.0.0.1:4222", "")
	mon     = flag.String("mon", "http://127.0.0.1:8222", "")
	pubs    = flag.Int("pubs", 4, "publisher connections")
	pool    = flag.Int("pool", 1000, "subject pool size (0 = high-cardinality 800k space)")
	wsubs   = flag.Int("wsubs", 200, "wildcard subs on the subscriber connection")
	lsubs   = flag.Int("lsubs", 2000, "literal subs on the subscriber connection")
	churn   = flag.Int("churn", 0, "wildcard sub+unsub pairs per second on one churn connection")
	conns   = flag.Int("conns", 0, "connection churn per second (connect, request-style inbox wildcard sub, close)")
	dur     = flag.Duration("dur", 10*time.Second, "")
	rateCap = flag.Int("rate", 0, "per-publisher msgs/s cap (0 = flat out)")
	deliver = flag.Bool("deliver", false, "subscribe so every published message is delivered once")
	phase   = flag.Duration("phase", 0, "if >0 alternate phases: A = pool subjects, no churn / B = high-cardinality subjects + churn")
	onetime = flag.Float64("onetime", 0, "fraction of publishes sent to one-time _INBOX subjects (reply-like)")
	reqrep  = flag.Int("reqrep", 0, "if >0: real nats.go request-reply, this many concurrent requesters per publisher connection")
)

var phaseB atomic.Bool

func subj(r *rand.Rand) string {
	return fmt.Sprintf("app%d.r%d.d%d.m%d", r.Intn(20), r.Intn(10), r.Intn(500), r.Intn(8))
}
func wild(r *rand.Rand) string {
	if r.Intn(2) == 0 {
		return fmt.Sprintf("app%d.r%d.d%d.*", r.Intn(20), r.Intn(10), r.Intn(500))
	}
	return fmt.Sprintf("app%d.r%d.*.m%d", r.Intn(20), r.Intn(10), r.Intn(8))
}

func varz() (inMsgs, outMsgs int64, cpu float64) {
	resp, err := http.Get(*mon + "/varz")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	var v struct {
		InMsgs  int64   `json:"in_msgs"`
		OutMsgs int64   `json:"out_msgs"`
		CPU     float64 `json:"cpu"`
	}
	json.NewDecoder(resp.Body).Decode(&v)
	return v.InMsgs, v.OutMsgs, v.CPU
}

func main() {
	flag.Parse()
	r := rand.New(rand.NewSource(1))
	// Subscriber connection.
	sc, err := nats.Connect(*url)
	if err != nil {
		panic(err)
	}
	var recv atomic.Int64
	h := func(m *nats.Msg) { recv.Add(1) }
	for i := 0; i < *wsubs; i++ {
		sc.Subscribe(wild(r), h)
	}
	for i := 0; i < *lsubs; i++ {
		sc.Subscribe(subj(r), h)
	}
	var poolS []string
	for i := 0; i < *pool; i++ {
		poolS = append(poolS, subj(r))
	}
	if *deliver {
		if *pool > 0 && *phase == 0 {
			seen := map[string]bool{}
			for _, ps := range poolS {
				if !seen[ps] {
					seen[ps] = true
					sc.Subscribe(ps, h)
				}
			}
		} else {
			for a := 0; a < 20; a++ {
				sc.Subscribe(fmt.Sprintf("app%d.>", a), h)
			}
		}
	}
	if *deliver && *onetime > 0 {
		sc.Subscribe("_INBOX.>", h)
	}
	if *reqrep > 0 {
		// responder: one queue subscription per service subject
		rc, err := nats.Connect(*url)
		if err != nil {
			panic(err)
		}
		seen := map[string]bool{}
		for _, ps := range poolS {
			if !seen[ps] {
				seen[ps] = true
				rc.QueueSubscribe(ps, "svc", func(m *nats.Msg) { m.Respond(m.Data) })
			}
		}
		rc.Flush()
	}
	sc.Flush()
	var stop atomic.Bool
	var reqs atomic.Int64
	var wg sync.WaitGroup
	payload := make([]byte, 16)
	for p := 0; p < *pubs; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			nc, err := nats.Connect(*url)
			if err != nil {
				panic(err)
			}
			defer nc.Close()
			rr := rand.New(rand.NewSource(int64(p + 100)))
			if *reqrep > 0 {
				var rw sync.WaitGroup
				for k := 0; k < *reqrep; k++ {
					rw.Add(1)
					go func(k int) {
						defer rw.Done()
						r2 := rand.New(rand.NewSource(int64(p*1000 + k)))
						for !stop.Load() {
							if _, err := nc.Request(poolS[r2.Intn(len(poolS))], payload, 2*time.Second); err == nil {
								reqs.Add(1)
							}
						}
					}(k)
				}
				rw.Wait()
				return
			}
			subs := make([]string, 1<<16)
			hc := make([]string, 1<<16)
			for i := range subs {
				if len(poolS) > 0 {
					subs[i] = poolS[rr.Intn(len(poolS))]
				} else {
					subs[i] = subj(rr)
				}
				hc[i] = subj(rr)
			}
			var tick *time.Ticker
			batch := 0
			if *rateCap > 0 {
				tick = time.NewTicker(time.Millisecond)
				batch = *rateCap / 1000
			}
			n := 0
			for !stop.Load() {
				if tick != nil {
					<-tick.C
					for j := 0; j < batch; j++ {
						nc.Publish(subs[n&(1<<16-1)], payload)
						n++
					}
					continue
				}
				if *onetime > 0 && rr.Float64() < *onetime {
					nc.Publish(fmt.Sprintf("_INBOX.P%d.%d", p, n), payload)
				} else if phaseB.Load() {
					nc.Publish(hc[n&(1<<16-1)], payload)
				} else {
					nc.Publish(subs[n&(1<<16-1)], payload)
				}
				n++
				if n%1000 == 0 {
					// keep the client from racing far ahead of the server
					nc.Flush()
				}
			}
		}(p)
	}
	var churned atomic.Int64
	if *churn > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cc, _ := nats.Connect(*url)
			defer cc.Close()
			rr := rand.New(rand.NewSource(77))
			gap := time.Second / time.Duration(*churn)
			next := time.Now()
			for !stop.Load() {
				if *phase > 0 && !phaseB.Load() {
					time.Sleep(time.Millisecond)
					next = time.Now()
					continue
				}
				s, _ := cc.Subscribe(wild(rr), h)
				s.Unsubscribe()
				churned.Add(1)
				next = next.Add(gap)
				if d := time.Until(next); d > 0 {
					time.Sleep(d)
				}
			}
		}()
	}
	if *conns > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gap := time.Second / time.Duration(*conns)
			next := time.Now()
			for !stop.Load() {
				c, err := nats.Connect(*url)
				if err == nil {
					// request-style inbox: one wildcard sub _INBOX.<nuid>.*
					inbox := nats.NewInbox()
					s, _ := c.Subscribe(inbox+".*", func(*nats.Msg) {})
					c.Flush()
					_ = s
					c.Close()
					churned.Add(1)
				}
				next = next.Add(gap)
				if d := time.Until(next); d > 0 {
					time.Sleep(d)
				}
			}
		}()
	}
	if *phase > 0 {
		go func() {
			for !stop.Load() {
				time.Sleep(*phase)
				phaseB.Store(!phaseB.Load())
			}
		}()
	}
	time.Sleep(2 * time.Second) // warmup
	i0, o0, _ := varz()
	t0 := time.Now()
	c0 := churned.Load()
	q0 := reqs.Load()
	time.Sleep(*dur)
	q1 := reqs.Load()
	i1, o1, cpu := varz()
	el := time.Since(t0).Seconds()
	c1 := churned.Load()
	stop.Store(true)
	wg.Wait()
	fmt.Printf("in_msgs/s=%.0f out_msgs/s=%.0f churn/s=%.0f req/s=%.0f server_cpu%%=%.0f\n",
		float64(i1-i0)/el, float64(o1-o0)/el, float64(c1-c0)/el, float64(q1-q0)/el, cpu)
}
