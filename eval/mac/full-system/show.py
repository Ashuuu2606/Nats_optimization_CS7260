import json,sys
for l in sys.stdin:
    if not l.startswith('{'): continue
    d=json.loads(l)
    print("%-12s %-26s pub/s=%8.0fk recv/s=%8.0fk lookups/msg=%s hit=%s cpu%%=%.0f" % (d['config'], d['label'], d.get('pubs_per_s',0)/1e3, d.get('recv_per_s',0)/1e3,
        ("%.2f" % (d['lookups_per_s']/max(d.get('pubs_per_s',1),1))) if d.get('lookups_per_s') else '-', ("%.3f" % d['hit_rate']) if d.get('hit_rate') is not None else '-', d.get('server_cpu_pct',0)))
