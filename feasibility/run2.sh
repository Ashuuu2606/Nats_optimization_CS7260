#!/bin/bash
# like run.sh but also reports server CPU microseconds per published message over the measured window
mode=$1; shift
taskset -c 0 ${BIN:-/home/claude/nats-server-proj} -c /home/claude/e2e/$mode.conf >/home/claude/e2e/server.log 2>&1 &
SP=$!
sleep 0.7
( sleep 2.05; awk '{print $14+$15}' /proc/$SP/stat > /tmp/claude-0/cpu0 ) &
out=$(taskset -c 1 /home/claude/projload "$@" 2>&1 | tail -1)
c1=$(awk '{print $14+$15}' /proc/$SP/stat)
kill $SP; wait $SP 2>/dev/null
c0=$(cat /tmp/claude-0/cpu0)
rate=$(echo "$out" | sed 's/.*in_msgs\/s=\([0-9]*\).*/\1/')
python3 -c "
c=($c1-$c0)*10000.0  # ticks -> us (100Hz)
dur=float("${DUR:-5.0}")
print('$out'.split(' server')[0], 'srv_cpu_us_per_msg=%.3f'%(c/($rate*dur)), 'srv_util=%.0f%%'%(c/dur/1e4))"
