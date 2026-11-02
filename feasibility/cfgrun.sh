#!/bin/bash
# usage: cfgrun.sh <cfgname> <projload args...>   cfg: stock | off | admit | full | selrb | adaptive
c=$1; shift
case $c in
  stock) NATS_SLC=stock ./run2.sh on "$@";;
  off) NATS_SLC=stock ./run2.sh off "$@";;
  admit) NATS_SLC=stock NATS_SLC_ADMIT=1 ./run2.sh on "$@";;
  selrb) NATS_SLC=stock NATS_SLC_SELRB=1 ./run2.sh on "$@";;
  adaptive) NATS_SLC=adaptive ./run2.sh on "$@";;
  part) NATS_SLC=part ./run2.sh on "$@";;
  v2) NATS_SLC=v2 ./run2.sh on "$@";;
  full) NATS_SLC=adaptive NATS_SLC_ADMIT=1 NATS_SLC_SELRB=1 NATS_SLC_REBUILD=1 ./run2.sh on "$@";;
esac
