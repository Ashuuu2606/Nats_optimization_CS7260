#!/usr/bin/env python3
"""Picks disjoint CPU lists for the server and the harness on this Linux node
and prints them as shell assignments:

    eval "$(python3 -I eval/pace/cpus.py)"   # sets SERVER_CPUS and CLIENT_CPUS

Rules:
  - only CPUs this process may run on (the job's cgroup) are used;
  - one hardware thread per physical core, so the server and the harness never
    share a core through SMT siblings, and the unused siblings stay idle;
  - the server gets the first SERVER_N cores (default 8, the most any plan
    asks for: the cores plan goes up to 8) of one NUMA node, and the harness
    CLIENT_N cores (default 8) placed by PLACEMENT:
      auto  (default) the next cores of the same node if it has enough,
            else the nearest other node;
      same  the same node, or fail;
      cross another node, even if the server's node has room.
    Comparing PLACEMENT=same and cross at equal SERVER_N and CLIENT_N (e.g.
    4 and 8 on a 12-core node) isolates the effect of NUMA placement.

With --show, it also prints the node's layout as comments.
"""
import collections
import os
import subprocess
import sys


def topology():
    out = subprocess.check_output(["lscpu", "-p=CPU,CORE,SOCKET,NODE"], text=True)
    allowed = os.sched_getaffinity(0)
    rows = []
    for line in out.splitlines():
        if line.startswith("#"):
            continue
        cpu, core, socket, node = (line.split(",") + ["", "", "", ""])[:4]
        cpu = int(cpu)
        if cpu not in allowed:
            continue
        socket = int(socket or 0)
        node = int(node) if node else socket
        rows.append((cpu, int(core or cpu), socket, node))
    return rows


def compact(cpus):
    """Formats [0, 1, 2, 5] as 0-2,5."""
    cpus = sorted(cpus)
    parts, i = [], 0
    while i < len(cpus):
        j = i
        while j + 1 < len(cpus) and cpus[j + 1] == cpus[j] + 1:
            j += 1
        parts.append(str(cpus[i]) if i == j else "%d-%d" % (cpus[i], cpus[j]))
        i = j + 1
    return ",".join(parts)


def main():
    server_n = int(os.environ.get("SERVER_N", "8"))
    client_n = int(os.environ.get("CLIENT_N", "8"))
    rows = topology()
    # First hardware thread of each physical core, grouped by NUMA node.
    first = {}
    for cpu, core, socket, node in sorted(rows):
        first.setdefault((socket, core), (cpu, node))
    by_node = collections.defaultdict(list)
    for cpu, node in sorted(first.values()):
        by_node[node].append(cpu)
    nodes = sorted(by_node)
    if "--show" in sys.argv:
        print("# allowed CPUs: %s (%d hardware threads, %d physical cores)" % (
            compact([r[0] for r in rows]), len(rows), len(first)))
        for n in nodes:
            print("# NUMA node %d: %d cores, first threads %s" % (n, len(by_node[n]), compact(by_node[n])))
    home = next((n for n in nodes if len(by_node[n]) >= server_n), None)
    if home is None:
        sys.exit("no NUMA node has %d allowed physical cores for the server" % server_n)
    placement = os.environ.get("PLACEMENT", "auto")
    if placement not in ("auto", "same", "cross"):
        sys.exit("PLACEMENT must be auto, same or cross, got %r" % placement)
    if placement == "same":
        home = next((n for n in nodes if len(by_node[n]) >= server_n + client_n), None)
        if home is None:
            sys.exit("PLACEMENT=same: no NUMA node has %d allowed physical cores" % (server_n + client_n))
    server = by_node[home][:server_n]
    rest = by_node[home][server_n:]
    if placement != "cross" and len(rest) >= client_n:
        client = rest[:client_n]
    else:
        other = next((n for n in nodes if n != home and len(by_node[n]) >= client_n), None)
        if other is None:
            sys.exit("not enough allowed physical cores for a %d-core harness on another NUMA node" % client_n)
        client = by_node[other][:client_n]
    print("SERVER_CPUS=%s" % compact(server))
    print("CLIENT_CPUS=%s" % compact(client))
    print("export SERVER_CPUS CLIENT_CPUS")


if __name__ == "__main__":
    main()
