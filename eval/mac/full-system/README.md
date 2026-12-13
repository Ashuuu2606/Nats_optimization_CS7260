# Track A experiments (Mac)

Builds: stock = upstream 64dda80, integrated = this branch's base 8135d59a
(Part A df904481), harness = Part C be931f05 (eval/harness).

    GOTOOLCHAIN=go1.26.9 go build -o bin/harness ./eval/harness
    GOTOOLCHAIN=go1.26.9 go build -o bin/nats-server-int .
    # stock: build 64dda80 into bin/nats-server-stock
    caffeinate -i all.sh        # resumes: completed runs are skipped

Arms are defined in run1.sh. Results: results/<test>.jsonl, one row
per run; progress in progress.log.

These runs were made on branch `exp/stock-a-mac`, from a top-level `exp/` folder. On `main` they live here, and the scripts run from this folder.
