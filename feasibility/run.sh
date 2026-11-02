#!/bin/bash
# usage: run.sh on|off <projload args...>
mode=$1; shift
taskset -c 0 ${BIN:-/home/claude/nats-server-proj} -c /home/claude/e2e/$mode.conf >/home/claude/e2e/server.log 2>&1 &
SP=$!
sleep 0.7
taskset -c 1 /home/claude/projload "$@"
kill $SP; wait $SP 2>/dev/null
exit 0
