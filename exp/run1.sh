#!/bin/bash
# run1.sh <arm> <label> <rep> <harness args...>: one harness run of an arm; prints its JSON row.
cd "$(dirname "$0")/.."
arm=$1; label=$2; rep=$3; shift 3
MECH=NATS_SLC_ADMIT=1,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1
case $arm in
  STOCK)        b=exp/bin/nats-server-stock; e="" ;;
  FULL)         b=exp/bin/nats-server-int; e="NATS_SLC_ADMIT=1,NATS_SLC_INDEX=trie,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1" ;;
  LIVE)         b=exp/bin/nats-server-int; e="$MECH,NATS_SLC_POLICY=1" ;;
  LIVE-noadmit) b=exp/bin/nats-server-int; e="NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1,NATS_SLC_POLICY=1" ;;
  SAME-ON)      b=exp/bin/nats-server-int; e="$MECH" ;;
  LIVE-no-lockfree) b=exp/bin/nats-server-int; e="NATS_SLC_ADMIT=1,NATS_SLC_SELRB=1,NATS_SLC_OPTSTORE=1,NATS_SLC_POLICY=1" ;;
  LIVE-no-optstore) b=exp/bin/nats-server-int; e="NATS_SLC_ADMIT=1,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_POLICY=1" ;;
  LIVE-no-selrb)    b=exp/bin/nats-server-int; e="NATS_SLC_ADMIT=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1,NATS_SLC_POLICY=1" ;;
  PLAIN-DIAG)   b=exp/bin/nats-server-int; e="" ;;
  *) echo "unknown arm $arm" >&2; exit 2 ;;
esac
env -u NATS_SLC_ADMIT -u NATS_SLC_INDEX -u NATS_SLC_SELRB -u NATS_SLC_LOCKFREE -u NATS_SLC_OPTSTORE -u NATS_SLC_POLICY -u NATS_SLC_SHADOW \
  ./exp/bin/harness -bin $b ${e:+-env $e} -label "$label" -config "$arm" -rep $rep -procs 4 -probe 0 "$@" 2>>exp/harness.err | grep '^{'
