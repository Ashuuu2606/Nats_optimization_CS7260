"""Offline launcher checks: real temporary Git worktrees, fake Go and Slurm.

    python3 -B -m unittest discover -s eval/pace -p '*_test.py'
"""
import csv
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


PACE = Path(__file__).resolve().parent
GIT = shutil.which("git")


class ReplicateTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="pace-launch-test-")
        self.addCleanup(self.tmp.cleanup)
        self.base = Path(self.tmp.name).resolve()
        self.repo = self.base / "repo with spaces"
        self.repo.mkdir()
        self.events = self.base / "events.jsonl"
        self.bin = self.base / "bin"
        self.bin.mkdir()
        self.go_bin = self.base / "go-bin"
        self.go_bin.mkdir()
        pace = self.repo / "eval/pace"
        pace.mkdir(parents=True)
        for name in ("replicate.sh", "setup.sh", "bench.sbatch", "matrix.sbatch", "part_b.sbatch"):
            shutil.copy2(PACE / name, pace / name)
        (self.repo / "server").mkdir()
        (self.repo / "server/fixture.go").write_text("package server\n")
        (self.repo / "go.mod").write_text("module fixture\n")
        partb = self.repo / "eval/part-b"
        partb.mkdir()
        (partb / "run.py").write_text("# fixture\n")
        (partb / "phase-harness.patch").write_text("# fixture\n")
        (self.repo / ".gitignore").write_text("eval/bin/\neval/.venv/\neval/pace/logs/\n")
        self.executable(self.repo / "eval/build.sh", self.python_stub("""
event = {'tool': 'build', 'refs': {k: os.environ[k] for k in
         ('STOCK_REF', 'POLICY_REF', 'POLICY_MERGE', 'PARTB_REF')}}
with open(os.environ['FAKE_EVENTS'], 'a') as f: f.write(json.dumps(event) + '\\n')
if os.environ.get('FAKE_BUILD_FAIL'): sys.exit(1)
Path('eval/bin').mkdir(exist_ok=True)
"""))
        self.git("init", "-q", "--initial-branch=main")
        self.git("config", "user.name", "Fixture")
        self.git("config", "user.email", "fixture@example.invalid")
        self.git("add", ".")
        self.git("-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null",
                 "commit", "-qm", "fixture")
        self.git("branch", "part-b-policy")
        self.git("branch", "part-a-mechanisms")
        self.commit = self.git("rev-parse", "HEAD").stdout.strip()
        origin = self.base / "origin.git"
        subprocess.run([GIT, "clone", "--bare", "-q", str(self.repo), str(origin)], check=True)
        self.git("remote", "add", "origin", str(origin))
        venv_python = self.repo / "eval/.venv/bin/python"
        venv_python.parent.mkdir(parents=True)
        self.executable(venv_python, "#!/bin/sh\nexit 0\n")
        self.executable(self.bin / "squeue", self.python_stub("""
print(os.environ.get('FAKE_ACTIVE', ''), end='')
"""))
        self.executable(self.bin / "sbatch", self.python_stub("""
args = sys.argv[1:]
prior = [json.loads(line) for line in Path(os.environ['FAKE_EVENTS']).read_text().splitlines()] if Path(os.environ['FAKE_EVENTS']).exists() else []
event = {'tool': 'sbatch', 'args': args, 'cwd': os.getcwd(),
         'env': {k: os.environ.get(k) for k in ('PLANS', 'PARTB_DIR', 'REPS', 'DUR',
          'REPEATS', 'POLICY_REF', 'POLICY_MERGE', 'STOCK_REF', 'PARTB_REF', 'POLICY_ENV', 'DRYRUN')}}
with open(os.environ['FAKE_EVENTS'], 'a') as f: f.write(json.dumps(event) + '\\n')
if '--test-only' in args:
    if os.environ.get('FAKE_PREFLIGHT_FAIL') and '--time=13:00:00' in args: sys.exit(1)
    print('preflight OK')
else:
    index = 1 + sum(e['tool'] == 'sbatch' and '--test-only' not in e['args'] for e in prior)
    if str(index) == os.environ.get('FAKE_SUBMIT_FAIL'): sys.exit(1)
    print(str(9000 + index) + ';ice')
"""))
        go = self.python_stub("""
event = {'tool': 'go', 'args': sys.argv[1:], 'cwd': os.getcwd()}
with open(os.environ['FAKE_EVENTS'], 'a') as f: f.write(json.dumps(event) + '\\n')
if sys.argv[1:] == ['version']: print('go version go1.26.9 linux/amd64')
""")
        self.executable(self.go_bin / "go", go)
        # No Go on PATH initially: exercise automatic module loading.
        os.symlink(sys.executable, self.bin / "python3")
        self.bash_env = self.base / "bash-env"
        self.bash_env.write_text('module() { export PATH="$FAKE_GO_BIN:$PATH"; }\n')
        self.env = {k: v for k, v in os.environ.items() if k not in (
            "DRYRUN", "POLICY_ENV", "PARTB_DIR", "PARTB_REF", "STOCK_REF", "POLICY_REF",
            "POLICY_MERGE", "REPS", "DUR", "REPEATS", "PPROF", "CALIBRATE", "PROCS",
            "SERVER_N", "CLIENT_N", "PARTITION", "ACCOUNT", "QOS", "WARMUP", "BURNIN",
            "MATRIX_FIRST_TIME", "MATRIX_SECOND_TIME", "PARTB_TIME", "BENCH_TIME")}
        self.env.update(PATH=f"{self.bin}:/usr/bin:/bin", BASH_ENV=str(self.bash_env),
                        FAKE_EVENTS=str(self.events), FAKE_GO_BIN=str(self.go_bin),
                        STOCK_REF="main", USER="fixture")

    @staticmethod
    def executable(path, text):
        path.write_text(text)
        path.chmod(0o755)

    @staticmethod
    def python_stub(body):
        return f"#!{sys.executable}\nimport json, os, sys\nfrom pathlib import Path\n" + body

    def git(self, *args):
        return subprocess.run([GIT, "-C", str(self.repo), *args], check=True,
                              text=True, capture_output=True)

    def run_launcher(self, *args, extra=None):
        # Launch from a nested directory, as in the user's SSH session.
        return subprocess.run(["/bin/bash", str(self.repo / "eval/pace/replicate.sh"), *args],
                              cwd=self.repo / "eval/pace", env={**self.env, **(extra or {})},
                              text=True, capture_output=True, timeout=30)

    def recorded(self):
        return [json.loads(line) for line in self.events.read_text().splitlines()] if self.events.exists() else []

    def submissions(self):
        return [e for e in self.recorded() if e["tool"] == "sbatch" and "--test-only" not in e["args"]]

    def jobs(self):
        path, = (self.repo / "eval/pace/logs").glob("replicate-*/jobs.tsv")
        with path.open() as f:
            return list(csv.DictReader(f, delimiter="\t"))

    def test_dry_run_has_no_side_effects(self):
        p = self.run_launcher("--dry-run")
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertEqual(p.stdout.count("sbatch --parsable"), 4)
        self.assertIn("afterok:FIRST_MATRIX_JOB_ID", p.stdout)
        self.assertFalse(self.recorded())
        self.assertFalse((self.repo / "eval/pace/logs").exists())
        self.assertFalse((self.base / "nats-part-b").exists())

    def test_setup_and_four_submissions(self):
        destination = self.base / "custom part b"
        p = self.run_launcher(extra={"PARTB_DIR": str(destination), "PARTITION": "coc-cpu",
                                     "ACCOUNT": "coc", "QOS": "coc-ice", "POLICY_ENV": "stray"})
        self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
        self.assertTrue((destination / "eval/part-b/run.py").is_file())
        self.assertEqual(subprocess.check_output([GIT, "-C", str(destination), "rev-parse", "HEAD"], text=True).strip(), self.commit)
        events = self.recorded()
        downloads = [e["cwd"] for e in events if e["tool"] == "go" and e["args"] == ["mod", "download"]]
        self.assertEqual(downloads, [str(self.repo), str(destination)])
        self.assertEqual(len([e for e in events if e["tool"] == "sbatch" and "--test-only" in e["args"]]), 4)
        build_index = next(i for i, e in enumerate(events) if e["tool"] == "build")
        first_submit = next(i for i, e in enumerate(events) if e["tool"] == "sbatch" and "--test-only" not in e["args"])
        self.assertLess(build_index, first_submit)
        submits = self.submissions()
        self.assertEqual(len(submits), 4)
        self.assertEqual(submits[1]["env"]["PLANS"], "headline partA lockfree onetime cores phase jsmqtt")
        self.assertEqual(submits[2]["env"]["PLANS"], "churn full")
        self.assertIn("--dependency=afterok:9002", submits[2]["args"])
        for e in submits:
            self.assertIn("--exclusive", e["args"])
            self.assertIn("--partition=coc-cpu", e["args"])
            self.assertIn("--account=coc", e["args"])
            self.assertIn("--qos=coc-ice", e["args"])
            self.assertIn("--chdir=" + str(self.repo), e["args"])
            self.assertEqual(e["env"]["PARTB_DIR"], str(destination))
            self.assertEqual(e["env"]["REPS"], "10")
            self.assertEqual(e["env"]["DUR"], "5s")
            self.assertEqual(e["env"]["REPEATS"], "3")
            self.assertIsNone(e["env"]["POLICY_ENV"])
            self.assertIsNone(e["env"]["DRYRUN"])
            for ref in ("STOCK_REF", "POLICY_REF", "POLICY_MERGE", "PARTB_REF"):
                self.assertEqual(e["env"][ref], self.commit)
        self.assertEqual([r["job_id"] for r in self.jobs()], ["9001", "9002", "9003", "9004"])
        manifest, = (self.repo / "eval/pace/logs").glob("replicate-*/run.json")
        self.assertEqual(json.loads(manifest.read_text())["source_commit"], self.commit)

    def test_preflight_failure_submits_nothing(self):
        p = self.run_launcher(extra={"FAKE_PREFLIGHT_FAIL": "1"})
        self.assertNotEqual(p.returncode, 0)
        self.assertFalse(self.submissions())
        self.assertFalse((self.base / "nats-part-b").exists())

    def test_build_failure_submits_nothing(self):
        p = self.run_launcher(extra={"FAKE_BUILD_FAIL": "1"})
        self.assertNotEqual(p.returncode, 0)
        self.assertFalse(self.submissions())
        self.assertEqual(self.jobs(), [])

    def test_active_job_in_checkout_stops_before_setup(self):
        p = self.run_launcher(extra={"FAKE_ACTIVE": f"42|{self.repo}/eval/..|partc-matrix\n"})
        self.assertNotEqual(p.returncode, 0)
        self.assertIn("still active", p.stderr)
        self.assertFalse(self.recorded())

    def test_invalid_repetitions_submit_nothing(self):
        p = self.run_launcher(extra={"REPS": "0"})
        self.assertNotEqual(p.returncode, 0)
        self.assertFalse(self.recorded())

    def test_dirty_part_b_is_preserved(self):
        self.git("worktree", "add", "-q", "--detach", str(self.base / "nats-part-b"), "HEAD")
        path = self.base / "nats-part-b/eval/part-b/run.py"
        path.write_text("# teammate changes\n")
        p = self.run_launcher()
        self.assertNotEqual(p.returncode, 0)
        self.assertEqual(path.read_text(), "# teammate changes\n")
        self.assertFalse(self.submissions())
        self.assertIn("not a clean checkout", p.stdout)

    def test_partial_submission_failure_records_existing_jobs(self):
        p = self.run_launcher(extra={"FAKE_SUBMIT_FAIL": "3"})
        self.assertNotEqual(p.returncode, 0)
        self.assertEqual(len(self.submissions()), 3)
        self.assertEqual([r["job_id"] for r in self.jobs()], ["9001", "9002"])
        self.assertIn("matrix-second submission failed", p.stderr)
        self.assertIn("9002", p.stderr)


if __name__ == "__main__":
    unittest.main()
