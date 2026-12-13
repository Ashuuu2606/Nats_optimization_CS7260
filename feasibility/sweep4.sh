#!/bin/bash
for rep in 1 2 3; do
 for spec in "-pool 1000 -churn 0" "-pool 1000 -churn 1000" "-pool 1000 -churn 10000" "-pool 0 -churn 0" "-pool 0 -churn 1000" "-pool 0 -churn 10000"; do
  for c in stock off part adaptive admit v2; do echo "S rep=$rep [$spec] cfg=$c $(./cfgrun.sh $c -dur 5s $spec)"; done
 done
 for c in stock off part adaptive admit v2; do echo "P rep=$rep [phase4s] cfg=$c $(DUR=16.0 ./cfgrun.sh $c -dur 16s -phase 4s -pool 1000 -churn 1000)"; done
 for spec in "-pool 0 -churn 1000 -deliver" "-pool 1000 -churn 10000 -deliver"; do
  for c in stock off v2; do echo "D rep=$rep [$spec] cfg=$c $(./cfgrun.sh $c -dur 5s $spec)"; done
 done
done
echo DONE
