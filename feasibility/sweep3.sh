#!/bin/bash
for rep in 1 2 3; do
 for f in 0.3 0.5; do for c in stock off admit full; do echo "R1 rep=$rep onetime=$f cfg=$c $(./cfgrun.sh $c -dur 5s -pool 1000 -deliver -onetime $f)"; done; done
 for c in stock off admit full; do echo "R2 rep=$rep reqrep cfg=$c $(./cfgrun.sh $c -dur 5s -pool 1000 -reqrep 32 -wsubs 0 -lsubs 0)"; done
 for c in stock off selrb full; do echo "R3 rep=$rep conns=200 cfg=$c $(./cfgrun.sh $c -dur 5s -pool 1000 -conns 200)"; done
done
echo DONE
