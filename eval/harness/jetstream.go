package main

import (
	"context"
	"math/rand"
	"strconv"
	"sync"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

// startJS creates a work-queue stream EVAL on js.>, pull consumers that
// together cover every subject once and ack each message, and publishers
// that wait for each PubAck. Both directions put one-time subjects through
// the shared cache: every PubAck goes to a unique _INBOX reply subject, and
// every ack to a unique $JS.ACK.EVAL.<consumer>.<counts>.<seq>... subject.
// Acknowledged messages leave the work queue, so memory stays bounded.
func startJS(url string, wg *sync.WaitGroup, lat *latencies) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	nc := connect(url)
	js, err := jetstream.New(nc)
	if err != nil {
		fatalf("jetstream: %v", err)
	}
	storage := jetstream.MemoryStorage
	if *jsStorage == "file" {
		storage = jetstream.FileStorage
	}
	stream, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name: "EVAL", Subjects: []string{"js.>"}, Storage: storage,
		Retention: jetstream.WorkQueuePolicy, MaxMsgs: 1_000_000, Discard: jetstream.DiscardOld,
	})
	if err != nil {
		fatalf("create stream: %v", err)
	}
	for i := range *consumers {
		var filters []string
		for g := i; g < groups; g += *consumers {
			filters = append(filters, "js.g"+strconv.Itoa(g)+".*")
		}
		if _, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
			Durable: "c" + strconv.Itoa(i), FilterSubjects: filters,
			AckPolicy: jetstream.AckExplicitPolicy, MaxAckPending: 20_000,
		}); err != nil {
			fatalf("create consumer: %v", err)
		}
		// Each consumer fetches on its own connection.
		cjs, _ := jetstream.New(connect(url))
		ccons, err := cjs.Consumer(ctx, "EVAL", "c"+strconv.Itoa(i))
		if err != nil {
			fatalf("bind consumer: %v", err)
		}
		if _, err := ccons.Consume(func(m jetstream.Msg) {
			m.Ack()
			cnt.recv.Add(1)
		}, jetstream.PullMaxMessages(1000)); err != nil {
			fatalf("consume: %v", err)
		}
	}
	for c := range *conns {
		pjs, err := jetstream.New(connect(url), jetstream.WithDefaultTimeout(*reqTimeout))
		if err != nil {
			fatalf("jetstream: %v", err)
		}
		for k := range *inflight {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r := rand.New(rand.NewSource(int64(c*1000 + k)))
				var mine []time.Duration
				for !stop.Load() {
					n := r.Intn(*services)
					subj := "js.g" + strconv.Itoa(n%groups) + ".s" + strconv.Itoa(n)
					t0 := time.Now()
					_, err := pjs.Publish(context.Background(), subj, payload)
					d := time.Since(t0)
					cnt.pubs.Add(1)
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
