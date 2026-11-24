#!/bin/bash
# Shows that the harness's stale-result probe detects stale match results, so
# that "0 violations" in a results table means something.
#
# Builds two broken servers from STOCK_REF (default main), each with one
# deliberate bug in server/sublist.go, and runs the probe against them and
# against stock:
#   noadd:    wildcard subscribes do not update cached results (addToCache
#             returns early), so a new subscriber misses messages;
#   noremove: wildcard unsubscribes do not update cached results
#             (removeFromCache returns early) AND deliverMsg no longer skips
#             closed subscriptions, so a removed subscriber still receives
#             messages.
# The probe must report missed deliveries for noadd, stale deliveries for
# noremove, and nothing for stock.
#
# Why noremove needs two bugs: stock marks a subscription closed when it is
# removed, and deliverMsg drops messages for closed subscriptions. A cached
# result that still lists a removed subscription therefore never delivers to
# it; it only costs the delivery attempt. Stale results can only lose
# messages for new subscriptions, which noadd shows.
set -euo pipefail
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.26.9}
root=$(git rev-parse --show-toplevel)
cd "$root"
B=eval/bin
[ -x $B/harness ] && [ -x $B/nats-server-stock ] || { echo "run eval/build.sh first" >&2; exit 1; }

build_broken() { # name function
	local wt
	wt=$(mktemp -d)
	git worktree add -q --detach "$wt" "${STOCK_REF:-main}"
	perl -0pi -e "s/(func \(s \*Sublist\) $2\(subject string[^{]*\{\n\tif s.cache == nil \{\n\t\treturn\n\t\})/\$1\n\tif !subjectIsLiteral(subject) {\n\t\treturn \/\/ deliberate bug for eval\/probe_check.sh\n\t}/" "$wt/server/sublist.go"
	if ! grep -q 'deliberate bug for eval/probe_check.sh' "$wt/server/sublist.go"; then
		git worktree remove --force "$wt"
		echo "could not inject the bug into $2" >&2
		exit 1
	fi
	if [ "$1" = noremove ]; then
		perl -0pi -e 's/(\t\/\/ New race detector forces this now.\n\tif )sub.isClosed\(\)/$1false \&\& sub.isClosed() \/* deliberate bug for eval\/probe_check.sh *\//' "$wt/server/client.go"
		if ! grep -q 'deliberate bug for eval/probe_check.sh' "$wt/server/client.go"; then
			git worktree remove --force "$wt"
			echo "could not disable the closed-subscription check in deliverMsg" >&2
			exit 1
		fi
	fi
	(cd "$wt" && go build -o "$root/$B/nats-server-$1" .)
	git worktree remove --force "$wt"
}
build_broken noadd addToCache
build_broken noremove removeFromCache

check() { # binary name -> "iterations missed stale errors"
	"$B/harness" -bin "$1" -config "$2" -label probe-check -traffic reqrep -inflight 8 \
		-wchurn 1000 -probe 300 -warmup 1s -dur 5s 2>/dev/null |
		python3 -c 'import json,sys; r=json.load(sys.stdin); print(r["probe_iters"], r["probe_missed"], r["probe_stale"], r["probe_errors"])'
}
fail=0
for name in noadd noremove stock; do
	bin=$B/nats-server-$name
	read -r it miss stale err <<< "$(check "$bin" "$name")"
	echo "$name: iterations=$it missed=$miss stale=$stale errors=$err"
	case $name in
	noadd) [ "$miss" -gt 0 ] || fail=1 ;;
	noremove) [ "$stale" -gt 0 ] || fail=1 ;;
	stock) [ $((miss + stale + err)) -eq 0 ] || fail=1 ;;
	esac
done
if [ $fail = 0 ]; then
	echo "PASS: the probe detects missed and stale deliveries and reports none for stock"
else
	echo "FAIL" >&2
	exit 1
fi
