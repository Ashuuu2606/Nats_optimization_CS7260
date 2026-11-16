package server

import (
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

// TestCacheServerSubsz checks that /subsz reports the cache counters.
func TestCacheServerSubsz(t *testing.T) {
	setCacheConfig(t, nil)
	s := RunServer(DefaultOptions())
	defer s.Shutdown()
	nc, err := nats.Connect(s.ClientURL())
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	sub, _ := nc.SubscribeSync("foo.*")
	for range 10 {
		nc.Publish("foo.bar", nil)
	}
	nc.Flush()
	for range 10 {
		if _, err := sub.NextMsg(time.Second); err != nil {
			t.Fatal(err)
		}
	}
	sz, err := s.Subsz(nil)
	if err != nil {
		t.Fatal(err)
	}
	if sz.NumLookups == 0 || sz.NumStores == 0 || sz.NumHits > sz.NumLookups || sz.NumWildcardUpdates == 0 {
		t.Fatalf("subsz cache counters missing: %+v", sz.SublistStats)
	}
}

// TestCacheServerSubscriptionChanges checks through a running server that a
// publisher's messages follow subscription changes, both while it matches
// against a lock-free sublist directly and after it has rebuilt its private
// result cache.
func TestCacheServerSubscriptionChanges(t *testing.T) {
	for _, c := range []cacheConfig{{"stock", nil}, {"lockfree", map[string]string{"NATS_SLC_LOCKFREE": "1"}}} {
		t.Run(c.name, func(t *testing.T) {
			setCacheConfig(t, c.env)
			s := RunServer(DefaultOptions())
			defer s.Shutdown()
			connect := func() *nats.Conn {
				nc, err := nats.Connect(s.ClientURL())
				if err != nil {
					t.Fatal(err)
				}
				return nc
			}
			pub, sc := connect(), connect()
			defer pub.Close()
			defer sc.Close()

			// publish sends n messages and requires each subscription in want
			// to receive exactly that many and every other one none.
			subs := map[string]*nats.Subscription{}
			publish := func(n int, want ...string) {
				t.Helper()
				for range n {
					pub.Publish("foo", nil)
				}
				pub.Flush()
				for name, sub := range subs {
					expect := 0
					if slices.Contains(want, name) {
						expect = n
					}
					for range expect {
						if _, err := sub.NextMsg(2 * time.Second); err != nil {
							t.Fatalf("subscription %s got fewer than %d messages: %v", name, n, err)
						}
					}
					if m, err := sub.NextMsg(10 * time.Millisecond); err == nil {
						t.Fatalf("subscription %s got an extra message on %s", name, m.Subject)
					}
				}
			}
			subscribe := func(name, subject string) {
				t.Helper()
				sub, err := sc.SubscribeSync(subject)
				if err != nil {
					t.Fatal(err)
				}
				sub.SetPendingLimits(-1, -1)
				subs[name] = sub
				sc.Flush()
			}

			subscribe("a", "foo")
			publish(10, "a")
			subscribe("b", "*")
			publish(10, "a", "b")
			// Enough stable messages for the publisher to rebuild its cache.
			publish(2*l1SettleMsgs, "a", "b")
			subs["a"].Unsubscribe()
			delete(subs, "a")
			sc.Flush()
			publish(10, "b")
			subscribe("c", ">")
			publish(2*l1SettleMsgs, "b", "c")
		})
	}
}

// BenchmarkCacheServerChurn publishes through a running server from four
// connections across 512 subjects, received by no one, by one connection
// subscribed to all of them, or by eight each subscribed to a share. Another
// connection subscribes and unsubscribes a literal subject at a fixed rate of
// pairs per second; each subscribe and unsubscribe advances the account's
// generation, which discards every publisher's private result cache. The timer stops when
// the publishers have flushed, so it measures what the server takes in.
func BenchmarkCacheServerChurn(b *testing.B) {
	subjects := make([]string, 512)
	for i := range subjects {
		subjects[i] = "svc.a" + strconv.Itoa(i%32) + ".b" + strconv.Itoa(i)
	}
	payload := make([]byte, 16)
	configs := []cacheConfig{{"stock", nil}, {"lockfree", map[string]string{"NATS_SLC_LOCKFREE": "1"}}}
	for _, subscribers := range []int{0, 1, 8} {
		for _, churn := range []int{0, 1000, 10000} {
			for _, c := range configs {
				name := "subscribers=" + strconv.Itoa(subscribers) + "/churn=" + strconv.Itoa(churn) + "/config=" + c.name
				b.Run(name, func(b *testing.B) {
					benchmarkCacheServerChurn(b, c.env, subscribers, churn, subjects, payload)
				})
			}
		}
	}
}

func benchmarkCacheServerChurn(b *testing.B, env map[string]string, subscribers, churn int, subjects []string, payload []byte) {
	setCacheConfig(b, env)
	s := RunServer(DefaultOptions())
	defer s.Shutdown()

	// With one subscriber it takes every subject; with more, each
	// takes the subjects of its share of the 32 groups.
	for i := range subscribers {
		sc, err := nats.Connect(s.ClientURL())
		if err != nil {
			b.Fatal(err)
		}
		defer sc.Close()
		for g := i; g < 32; g += subscribers {
			subject := "svc.a" + strconv.Itoa(g) + ".*"
			if subscribers == 1 {
				subject = "svc.>"
				g = 32
			}
			sub, _ := sc.Subscribe(subject, func(*nats.Msg) {})
			sub.SetPendingLimits(-1, -1)
		}
		sc.Flush()
	}

	var done sync.WaitGroup
	stop := make(chan struct{})
	if churn > 0 {
		cc, err := nats.Connect(s.ClientURL())
		if err != nil {
			b.Fatal(err)
		}
		defer cc.Close()
		done.Add(1)
		go func() {
			defer done.Done()
			interval := time.Second / time.Duration(churn)
			next := time.Now()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				if s, err := cc.SubscribeSync("churn." + strconv.Itoa(i)); err == nil {
					s.Unsubscribe()
				}
				next = next.Add(interval)
				time.Sleep(time.Until(next))
			}
		}()
	}

	const publishers = 4
	conns := make([]*nats.Conn, publishers)
	for i := range conns {
		var err error
		if conns[i], err = nats.Connect(s.ClientURL()); err != nil {
			b.Fatal(err)
		}
		defer conns[i].Close()
	}
	b.ResetTimer()
	var wg sync.WaitGroup
	for p, nc := range conns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := p; i < b.N; i += publishers {
				nc.Publish(subjects[i%len(subjects)], payload)
			}
			nc.Flush()
		}()
	}
	wg.Wait()
	b.StopTimer()
	close(stop)
	done.Wait()
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds()/1e6, "Mmsgs/s")
}
