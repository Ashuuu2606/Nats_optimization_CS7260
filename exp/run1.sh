#!/bin/bash
# run1.sh <arm> <label> <rep> <harness args...>: one harness run of an arm; prints its JSON row.
cd "$(dirname "$0")/.."
arm=$1; label=$2; rep=$3; shift 3
MECH=NATS_SLC_ADMIT=1,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1
G=NATS_SLC_POLICY=1,NATS_SLC_POLICY_SHADOW=1,NATS_SLC_POLICY_ABORT=1
TUNE=$G,NATS_SLC_POLICY_OFF_BELOW=0.75,NATS_SLC_POLICY_KEEP_ABOVE=0.85
x=
case $arm in
  STOCK) b=exp/bin/nats-server-stock; e="" ;;
  OFF)   b=exp/bin/nats-server-int; e="$MECH"; x=-nocache ;;
  ON)    b=exp/bin/nats-server-int; e="$MECH" ;;
  LIVE)  b=exp/bin/nats-server-int; e="$MECH,NATS_SLC_POLICY=1" ;;
  TUNED) b=exp/bin/nats-server-int; e="$MECH,$TUNE" ;;
  T70)   b=exp/bin/nats-server-int; e="$MECH,$G,NATS_SLC_POLICY_OFF_BELOW=0.70,NATS_SLC_POLICY_KEEP_ABOVE=0.80" ;;
  T80)   b=exp/bin/nats-server-int; e="$MECH,$G,NATS_SLC_POLICY_OFF_BELOW=0.80,NATS_SLC_POLICY_KEEP_ABOVE=0.90" ;;
  FAST)  b=exp/bin/nats-server-int; e="$MECH,$TUNE,NATS_SLC_POLICY_SHADOW_CONTINUOUS=1" ;;
  *) echo "unknown arm $arm" >&2; exit 2 ;;
esac
env -u GOMAXPROCS ./exp/bin/harness -bin $b ${e:+-env $e} -label "$label" -config "$arm" -rep $rep -procs 4 -probe 0 $x "$@" 2>>exp/harness.err | grep '^{'
