"""Recompute the Part A comparisons in results/part-a/pace_replication.txt
from Part C's Phase 2 PACE results.

    python3 results/part-a/pace_replication.py <dir with the Phase 2 *.jsonl>

Account runs and rate-capped (-load@) runs are left out: their throughput does
not depend on the configuration.
"""
import json,sys,glob,statistics as st
from collections import defaultdict
R=defaultdict(lambda: defaultdict(dict))
for f in glob.glob(sys.argv[1]+'/*.jsonl'):
    if f.endswith(('_pprof.jsonl', '_calibration.jsonl', '_reuse.jsonl', '_expected.jsonl')):
        continue
    plan=f.split('_')[-1][:-6]
    for l in open(f):
        d=json.loads(l)
        if d.get('accounts') or 'acct' in d['label'] or '-load@' in d['label']: continue
        d['tput']=d['reqs_per_s'] if d['args']['traffic'] in ('reqrep','mixed') else d['in_msgs_per_s']
        R[(plan,d['label'])][d['config']][d['rep']]=d
def rank(v):
    o=sorted(range(len(v)),key=lambda i:v[i]); r=[0.0]*len(v); i=0
    while i<len(o):
        j=i
        while j+1<len(o) and v[o[j+1]]==v[o[i]]: j+=1
        for k in range(i,j+1): r[o[k]]=(i+j)/2
        i=j+1
    return r
def sp(a,b):
    ra,rb=rank(a),rank(b); ma,mb=st.mean(ra),st.mean(rb)
    return sum((x-ma)*(y-mb) for x,y in zip(ra,rb))/(sum((x-ma)**2 for x in ra)*sum((y-mb)**2 for y in rb))**.5
def ratio(c,a,b):
    reps=[r for r in c[a] if r in c[b]]; return st.median(c[a][r]['tput']/c[b][r]['tput'] for r in reps)
med=lambda c,a,f: st.median(f(c[a][r]) for r in c[a])

rr=lambda k: k[1].startswith(('rr','mixed'))
for on,off in (("parta-off","parta-nocache"),("parta-off-noprobe","parta-nocache-noprobe")):
    for name,keep in (("all",lambda k:True),("rr/mixed",rr)):
        rows=[(ratio(c,on,off), med(c,on,lambda d:d['write_lock_held_ns']/(d['window_s']*1e9)), med(c,on,lambda d:d.get('hit_rate') or 0)) for k,c in R.items() if on in c and off in c and keep(k)]
        y=[r[0] for r in rows]
        print("%-18s vs %-22s %-8s n=%2d  Spearman: held %+.2f  hits/lookup %+.2f" % (on,off,name,len(rows),sp(y,[r[1] for r in rows]),sp(y,[r[2] for r in rows])))
for on,off,name in (("admit+trie+selrb+lockfree+optstore","parta-nocache","combined+optstore vs Off"),
                    ("admit+trie+selrb+lockfree+optstore-noprobe","parta-nocache-noprobe","same, probe off"),
                    ("admit+trie+selrb+lockfree+optstore","admit+trie+selrb+lockfree","optstore on combined")):
    v=sorted((ratio(c,on,off),k[0]+"/"+k[1]) for k,c in R.items() if on in c and off in c); r=[x for x,_ in v]
    print("%-26s n=%2d median %.2f  better>2%% %2d  within2%% %2d  worse>2%% %2d  min %.2f (%s)  max %.2f (%s)" % (name,len(r),st.median(r),sum(x>1.02 for x in r),sum(.98<=x<=1.02 for x in r),sum(x<.98 for x in r),v[0][0],v[0][1],v[-1][0],v[-1][1]))
    if name=="optstore on combined":
        print("   above 1.02:", ", ".join("%s %.2f"%(b,a) for a,b in v if a>1.02))
    if name=="combined+optstore vs Off":
        print("   below 0.98:", ", ".join("%s %.2f"%(b,a) for a,b in v if a<.98))
