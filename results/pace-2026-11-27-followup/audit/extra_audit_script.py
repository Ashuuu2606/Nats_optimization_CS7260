"""Validate the archived Phase 2 artifacts without PACE or new measurements."""

from collections import Counter, defaultdict
import csv
import gzip
import importlib.util
import json
import math
from pathlib import Path
import re
import statistics

root = Path(__file__).resolve().parents[1]
record = root / 'launch'
out = root / 'audit'
base = json.loads((out / 'validation.json').read_text())
spec = importlib.util.spec_from_file_location('check_results', root.parents[1] / 'eval/pace/check_results.py')
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)
errors, warnings = [], []
fields = ('num_write_locks', 'write_lock_wait_ns', 'write_lock_held_ns')
combined = 'admit+trie+selrb+lockfree+optstore'
switches = dict(NATS_SLC_ADMIT='1', NATS_SLC_INDEX='trie', NATS_SLC_SELRB='1',
                NATS_SLC_LOCKFREE='1', NATS_SLC_OPTSTORE='1')
plans, unmet, churn, diagnostics = [], [], [], []
totals = Counter()


def require(ok, message):
    if not ok:
        errors.append(message)


def read(path):
    try:
        return [json.loads(line) for line in path.read_text().splitlines()]
    except (OSError, ValueError) as exc:
        errors.append(f'{path.name}: {exc}')
        return []


def metric_values(row, context):
    require(all(type(row.get(f)) is int and 0 <= row[f] < 2**63 for f in fields),
            f'{context}: missing or invalid lock metrics')


for name in base['matrix_files']:
    path = root / 'part-c' / Path(name).name
    plan = mod.plan_of(path)[1]
    rows = read(path)
    pairs, reps = mod.read_expected(path.with_name(path.stem + '_expected.tsv'))
    pair_counts = Counter(pairs)
    require(all(n == 1 for n in pair_counts.values()), f'{plan}: duplicate manifest pairs')
    require(reps == 10, f'{plan}: manifest does not request ten repeats')
    by_id = {(r['label'], r['config'], str(r['rep'])): r for r in rows}
    new_rows = []
    for row in rows:
        context = f"{plan}/{row['label']}/{row['config']}/rep{row['rep']}"
        metric_values(row, context)
        require('Gold 6226' in row.get('cpu_model', ''), f'{context}: wrong CPU model')
        require(row.get('harness_go') == 'go1.26.9', f'{context}: wrong harness toolchain')
        require(row['args'].get('warmup') == '2s' and row['args'].get('dur') == '5s',
                f'{context}: wrong trial timing')
        if row['config'].startswith('stock'):
            require(all(row[f] == 0 for f in fields), f'{context}: stock has nonzero lock metrics')
        for account in row.get('accounts', []):
            metric_values(account, context + '/' + account['account'])
        if row['config'] in (combined, combined + '-noprobe'):
            new_rows.append(row)
            env = dict(item.split('=', 1) for item in row['env'].split(',') if item)
            require(env == switches, f'{context}: combined configuration has wrong switches')
        offered = row.get('offered_per_s') or 0
        _, achieved = mod.headline(row)
        if offered and achieved < .98 * offered:
            unmet.append(dict(plan=plan, label=row['label'], config=row['config'], rep=row['rep'],
                              offered=offered, achieved=achieved, fraction=achieved / offered))
        for flag, field in (('wchurn', 'wchurn_per_s'), ('lchurn', 'lchurn_per_s')):
            target = int(row['args'].get(flag, '0'))
            if target > 0 and row.get(field, 0) < .95 * target:
                churn.append(dict(plan=plan, label=row['label'], config=row['config'], rep=row['rep'],
                                  kind=flag, target=target, achieved=row.get(field, 0),
                                  fraction=row.get(field, 0) / target))
    require(bool(new_rows), f'{plan}: missing combined configuration')
    require(any(r['num_write_locks'] > 0 and r['write_lock_held_ns'] > 0 for r in new_rows),
            f'{plan}: combined configuration lock metrics are all zero')

    with path.with_suffix('.csv').open() as f:
        exported = list(csv.DictReader(f))
    require(len(exported) == len(rows), f'{plan}: CSV row count differs from JSONL')
    seen = Counter()
    for row in exported:
        key = row['label'], row['config'], row['rep']
        seen[key] += 1
        require(None not in row, f'{plan}: malformed CSV row')
        original = by_id.get(key)
        require(original is not None, f'{plan}: unknown CSV trial {key}')
        if original is not None:
            try:
                require(all(int(row[f]) == original[f] for f in fields),
                        f'{plan}: CSV lock metrics differ from JSONL for {key}')
            except (KeyError, ValueError):
                errors.append(f'{plan}: missing or invalid CSV lock metrics for {key}')
    require(set(seen) == set(by_id) and all(n == 1 for n in seen.values()),
            f'{plan}: CSV trial identities do not match JSONL')

    prof = read(path.with_name(path.stem + '_pprof.jsonl'))
    prof_ids = Counter((r.get('label'), r.get('config')) for r in prof)
    require(prof_ids == pair_counts, f'{plan}: missing, extra, or duplicate profiling trials')
    profile_bytes = 0
    for row in prof:
        prefix = row.get('pprof')
        require(bool(prefix) and row.get('rep') == 0, f'{plan}: invalid profile identity')
        for field in mod.COUNTERS:
            if row.get(field, 0):
                diagnostics.append(dict(plan=plan, stage='profile', label=row['label'],
                                        config=row['config'], field=field, value=row[field]))
        if not prefix:
            continue
        for suffix in ('_cpu.pb.gz', '_heap.pb.gz', '_allocs.pb.gz'):
            artifact = path.with_name(path.stem + '_pprof') / (prefix + suffix)
            try:
                profile_bytes += artifact.stat().st_size
                with gzip.open(artifact, 'rb') as f:
                    require(bool(f.read()), f'{plan}: empty profile {artifact.name}')
            except (OSError, EOFError) as exc:
                errors.append(f'{plan}: unreadable profile {artifact.name}: {exc}')

    cal = read(path.with_name(path.stem + '_calibration.jsonl'))
    cal_counts = Counter(r.get('config') for r in cal)
    expected_cal = {r['config'] for r in rows if not r['bin'].endswith('nats-server-stock')
                    and not r['config'].endswith('-noprobe')}
    require(set(cal_counts) == expected_cal and all(n == 1 for n in cal_counts.values()),
            f'{plan}: incomplete or duplicate calibration configurations')
    for row in cal:
        costs = row.get('costs_ns')
        require(isinstance(costs, dict) and bool(costs), f'{plan}: empty calibration costs')
        if isinstance(costs, dict):
            require(set(costs) == {'Off', 'OnScan', 'OnDense', 'OnTrie'},
                    f'{plan}: incomplete calibration modes')
            for mode, values in costs.items():
                require(isinstance(values, dict) and set(values) ==
                        {'Hit', 'Store', 'Reject', 'WildcardBase', 'WildcardPerMatch', 'Enter'},
                        f'{plan}/{mode}: incomplete calibration cost fields')
                if isinstance(values, dict):
                    require(all(isinstance(v, (int, float)) and math.isfinite(v) and v >= 0
                                for v in values.values()), f'{plan}/{mode}: invalid calibration costs')

    reuse_count = 0
    if plan in ('accounts', 'zipf', 'mixed'):
        reuse = read(path.with_name(path.stem + '_reuse.jsonl'))
        labels = {r['label'] for r in rows}
        require(Counter(r.get('label') for r in reuse) == Counter({label: 1 for label in labels}),
                f'{plan}: incomplete or duplicate reuse passes')
        require(all(bool(r.get('reuse')) for r in reuse), f'{plan}: empty reuse histograms')
        reuse_count = len(reuse)
        for row in reuse:
            for field in mod.COUNTERS:
                if row.get(field, 0):
                    diagnostics.append(dict(plan=plan, stage='reuse', label=row['label'],
                                            config=row['config'], field=field, value=row[field]))

    machine = path.with_name(path.stem + '_machine.txt').read_text()
    topology = {int(node): mod.cpu_set(mask.strip()) for node, mask in
                re.findall(r'^NUMA node(\d+) CPU\(s\):\s*(.+)$', machine, re.M)}
    if plan in ('conns-same4', 'conns-cross4'):
        require(bool(topology), f'{plan}: missing NUMA topology')
        for row in rows:
            server = mod.cpu_set(row['server_cpus_allowed'])
            client = mod.cpu_set(row['harness_cpus_allowed'])
            sn = {node for node, cpus in topology.items() if cpus & server}
            cn = {node for node, cpus in topology.items() if cpus & client}
            require(len(server) == 4 and len(client) == 8, f'{plan}: wrong CPU counts')
            require(len(sn) == len(cn) == 1 and ((sn == cn) == (plan == 'conns-same4')),
                    f'{plan}: wrong NUMA placement')
    if plan == 'conns':
        require(all(len(mod.cpu_set(r['server_cpus_allowed'])) == 8 for r in rows),
                'conns: not all server trials use eight cores')
    header = path.with_suffix('.md').read_text().splitlines()
    binary_line = next((s for s in header if s.startswith('- Binaries:')), '')
    require(all(s in binary_line for s in ('865fba20', 'cb90e58b', '8135d59a+df904481', 'go1.26.9')),
            f'{plan}: binary provenance differs from launch pins')

    info = dict(plan=plan, measured=len(rows), combined=len(new_rows), profiles=len(prof),
                profile_files=3 * len(prof), compressed_profile_bytes=profile_bytes,
                calibrations=len(cal), reuse=reuse_count, lock_fields_verified=True,
                csv_verified=True, numa_verified=plan in ('conns-same4', 'conns-cross4'))
    plans.append(info)
    totals.update({key: info[key] for key in ('measured', 'combined', 'profiles', 'profile_files',
                                             'compressed_profile_bytes', 'calibrations', 'reuse')})
    print(json.dumps(info), flush=True)

log_issues = []
pattern = re.compile(r'run failed:|calibration failed|harness:|panic:|fatal error:|Traceback|'
                     r'oom_kill|out.of.memory|slurmstepd:.*error|TIME LIMIT|CANCELLED|Killed', re.I)
for jid in range(7376546, 7376553):
    name = ('partb-' if jid == 7376552 else 'matrix-') + str(jid) + '.out'
    for number, line in enumerate((root / 'logs' / name).read_text().splitlines(), 1):
        if pattern.search(line):
            log_issues.append(dict(log=name, line=number, text=line))
require(not log_issues, f'{len(log_issues)} failure/diagnostic messages found in job logs')

partb = root / 'part-b'
pinning = json.loads((partb / 'pinning.json').read_text())
provenance = json.loads((partb / 'provenance.json').read_text())
require(str(pinning.get('rate_per_conn')) == '0', 'Part B: rate cap was not removed')
require('Gold 6226' in pinning.get('cpu_model', ''), 'Part B: wrong CPU model')
require(provenance.get('integrated_head', '').startswith('8135d59a'), 'Part B: wrong policy source')
require(provenance.get('go') == 'go1.26.9', 'Part B: wrong toolchain')
for row in read(partb / 'runs.jsonl'):
    name = f"{row['label']}-{row['rep']}-{row['config']}.json"
    full = read(partb / name)
    if full:
        require(str(full[0].get('args', {}).get('rate')) == '0', f'Part B/{name}: nonzero rate cap')

unmet_groups = defaultdict(list)
for row in unmet:
    unmet_groups[row['plan'], row['label'], row['config']].append(row['fraction'])
load_summary = [dict(plan=k[0], label=k[1], config=k[2], missed_repetitions=len(v),
                     minimum_fraction=min(v), median_missed_fraction=statistics.median(v))
                for k, v in sorted(unmet_groups.items())]
if diagnostics:
    warnings.append(f'{len(diagnostics)} nonzero error counters in unmeasured diagnostic passes')
if unmet:
    warnings.append(f'{len(unmet)} trials achieved less than 98% of offered load')
if churn:
    warnings.append(f'{len(churn)} churn streams achieved less than 95% of requested churn')
report = dict(totals=dict(totals), plans=plans, errors=errors, warnings=warnings,
              log_issues=log_issues, diagnostic_counters=diagnostics, unmet_load=unmet,
              unmet_load_groups=load_summary, below_churn_target=churn,
              part_b_pinning=pinning, part_b_provenance=provenance,
              part_b_actual_affinity_recorded=False,
              part_b_harness_note='Part B uses its pinned historical harness; actual affinity and new lock fields are not recorded there.')
(out / 'extra_validation.json').write_text(json.dumps(report, indent=2) + '\n')
print('TOTALS:', json.dumps(dict(totals)), flush=True)
print('ERRORS:', len(errors), errors[:20], flush=True)
print('WARNINGS:', warnings, flush=True)
print('UNMET LOAD GROUPS:', json.dumps(load_summary), flush=True)
print('LOG ISSUES:', json.dumps(log_issues[:20]), flush=True)
print('DIAGNOSTIC COUNTERS:', json.dumps(diagnostics[:20]), flush=True)
