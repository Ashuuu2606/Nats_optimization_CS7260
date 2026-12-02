# Track A experiments (Mac)

Builds: stock = upstream 64dda80, integrated = this branch's base 8135d59a
(Part A df904481), harness = Part C be931f05 (eval/harness).

    GOTOOLCHAIN=go1.26.9 go build -o exp/bin/harness ./eval/harness
    GOTOOLCHAIN=go1.26.9 go build -o exp/bin/nats-server-int .
    # stock: build 64dda80 into exp/bin/nats-server-stock
    caffeinate -i exp/all.sh        # resumes: completed runs are skipped

Arms are defined in exp/run1.sh. Results: exp/results/<test>.jsonl, one row
per run; progress in exp/progress.log.
