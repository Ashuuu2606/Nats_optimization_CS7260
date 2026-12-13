#!/bin/bash
for rep in 1 2; do for pool in 1000 0; do for c in "-churn 0" "-churn 100" "-churn 1000" "-churn 10000"; do for m in on:stock off:stock on:flush on:part on:hybrid; do cfg=${m%%:*}; mode=${m##*:}; r=$(NATS_SLC=$mode ./run.sh $cfg -dur 5s -pool $pool $c 2>&1 | tail -1); echo "rep=$rep pool=$pool $c cfg=$cfg mode=$mode $r"; done; done; done; done
echo DONE
