"""Install the pilot's extra workloads into the temporary Part C phase driver."""
from pathlib import Path


def install(path: Path, patch):
    patch(path, 'type changeSample struct {', '''var (
        pilotSteady = flag.String("pilot-steady", "", "reuse, unique, or twice throughout")
        pilotHostile = flag.String("pilot-hostile", "unique", "unique or twice before reuse")
        pilotTrie = flag.Bool("pilot-trie", false, "add nonmatching fixed subscriptions")
    )

    type changeSample struct {''')
    patch(path, 'changeCheck(sub.FlushTimeout(3 * time.Second))', '''if *pilotTrie {
        // Literal, wildcard and mixed prefixes are explored, then miss at
        // the absent fourth token. Only svc.> can deliver a test publish.
        patterns := []string{"svc.*.*.tail", "*.*.*.tail"}
        for i:=0;i<groups;i++ {
            g:=strconv.Itoa(i)
            patterns=append(patterns,"svc.g"+g+".*.tail","*.g"+g+".*.tail")
        }
        for i:=0;i<768;i++ {
            n:=strconv.Itoa(i)
            patterns=append(patterns,"svc.*.s"+n+".tail","*.*.s"+n+".tail",subject("svc",i)+".tail")
        }
        for _, pattern := range patterns {
            _, err := sub.Subscribe(pattern, func(*nats.Msg) { panic("diagnostic subscription matched") })
            changeCheck(err)
        }
    }
    changeCheck(sub.FlushTimeout(3 * time.Second))''')
    patch(path, 'var name string\n\t\t\t\tif unique {', '''var name string
                if *pilotSteady != "" {
                    unique = *pilotSteady == "unique"
                }
                twice := *pilotSteady == "twice" ||
                    (*pilotSteady == "" && *changing == 2 && !b && *pilotHostile == "twice")
                if twice {
                    // Each 2048-message batch is first seen on publisher id
                    // and replayed by id+1 in the next batch, before retirement.
                    const batchSize = 2048
                    batch, slot := n / batchSize, n % batchSize
                    source := id
                    if batch % 2 == 1 { source = (id+3)%4 }
                    name = "svc.t"+strconv.Itoa(source)+".s"+strconv.FormatInt(batch/2*batchSize+slot,10)
                } else if unique {''')
