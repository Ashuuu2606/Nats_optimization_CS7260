#!/bin/bash
# usage: prof.sh tag on|off <projload args>
tag=$1; mode=$2; shift 2
taskset -c 0 ${BIN:-/home/claude/nats-server-proj} -c /home/claude/e2e/$mode.conf >/home/claude/e2e/server.log 2>&1 &
SP=$!
sleep 0.7
( sleep 3.5; curl -s -o /home/claude/e2e/prof_$tag.pb.gz "http://127.0.0.1:6060/debug/pprof/profile?seconds=5" ) &
taskset -c 1 /home/claude/projload -dur 8s "$@"
wait %2 2>/dev/null
kill $SP; wait $SP 2>/dev/null
exit 0
