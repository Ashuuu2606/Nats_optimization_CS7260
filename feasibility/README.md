# NATS sublist cache feasibility (CS 7260)

Base: github.com/nats-io/nats-server @ 64dda80 (Oct 9, 2026), Go 1.26.9.

    git clone https://github.com/nats-io/nats-server && cd nats-server
    git checkout 64dda80 && git apply ../proj-cidx.patch
    go build -o nats-server-proj . && go build -o projload ./projload

Strategy at startup: NATS_SLC=stock|index|hybrid|part|flush|adaptive
Cache fully off: use off.conf (no_sublist_cache: true).

Microbenchmarks:  PROJ=1 NATS_SLC=<mode> go test ./server/ -run 'TestProjE1|TestProjE2|TestProjE5' -v
Correctness:      NATS_SLC=<mode> go test ./server/ -race -run 'TestSublist|TestProjDifferential|TestProjAdaptiveConcurrent'
End-to-end:       BIN=./nats-server-proj NATS_SLC=<mode> ./run.sh on|off -pool 1000|0 -churn <rate>
                  (edit the projload path in run.sh; server pinned to CPU 0, load to CPU 1)
Profiles:         ./prof.sh <tag> on <projload args>; go tool pprof -top -cum nats-server-proj prof_<tag>.pb.gz

Result files: e2e_modes.txt (all fixed strategies, 2 reps), e2e_adaptive.txt, e2e_sweep1.txt (first stock on/off sweep),
nats_e*.txt (microbenchmarks), profiles/ (pprof).
