"""Test every shipped alert with a firing series and a healthy evaluation."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import yaml

groups = yaml.safe_load(Path("examples/monitoring/rules.yaml").read_text())["spec"]
rules = {r["alert"]: r for group in groups["groups"] for r in group["rules"]}
tests = []
covered = set()


def case(name, samples, labels=None):
    name = "SecretContract" + name
    rule = rules[name]
    covered.add(name)
    summary = rule["annotations"]["summary"]
    if name.endswith("NotReady"):
        summary = "Check apps/web"
    expected = {"exp_labels": {**(labels or {}), **rule["labels"]},
                "exp_annotations": {"summary": summary}}
    tests.append({"interval": "1m", "input_series": [{"series": k, "values": v} for k, v in samples.items()],
                  "alert_rule_test": [{"eval_time": "20m", "alertname": name, "exp_alerts": [expected]}]})


case("NotReady", {'secretcontract_ready{contract_namespace="apps",contract="web"}': '0x21'},
     {"contract_namespace": "apps", "contract": "web"})
case("ReconcileErrors", {'controller_runtime_reconcile_errors_total{controller="secretcontract"}': "0+1x21"})
case("OperatorMissing", {})
case("Stale", {"secretcontract_last_evaluation_timestamp": "0x21"})
case("PatchFailures", {"secretcontract_patch_failures_total": "0+1x21"})
for days in (30, 14, 7, 1):
    case(f"Certificate{days}Days", {"secretcontract_certificate_expiry_seconds": f"{days*86400}x21"})
case("JWTExpiring", {"secretcontract_jwt_expiry_seconds": "3600x21"})
case("JWTExpired", {"secretcontract_jwt_expiry_seconds": "0x21"})
case("NoLeader", {"secretcontract_active_leader": "0x21"})
case("QueueStalled", {'workqueue_depth{name="secretcontract"}': "2x21",
                      'workqueue_work_duration_seconds_count{name="secretcontract"}': "0x21"}, {"name": "secretcontract"})
case("StatusWritesFailing", {'secretcontract_status_writes_total{result="error"}': "0+1x21"})
assert covered == set(rules), "missing alert scenario"
healthy = {'up{job="secret-contract-operator"}': "1x21", "secretcontract_ready": "1x21",
           "secretcontract_active_leader": "1x21", "secretcontract_last_evaluation_timestamp": "0+60x21",
           "secretcontract_certificate_expiry_seconds": "3000000x21", "secretcontract_jwt_expiry_seconds": "7200x21",
           'workqueue_depth{name="secretcontract"}': "1x21",
           'workqueue_work_duration_seconds_count{name="secretcontract"}': "0+1x21"}
tests.append({"interval": "1m", "input_series": [{"series": k, "values": v} for k, v in healthy.items()],
              "alert_rule_test": [{"eval_time": "20m", "alertname": name, "exp_alerts": []} for name in rules]})
with tempfile.TemporaryDirectory() as folder:
    Path(folder, "rules.yml").write_text(json.dumps(groups))
    Path(folder, "tests.yml").write_text(json.dumps({"rule_files": ["rules.yml"], "tests": tests}))
    subprocess.run(["docker", "run", "--rm", "-v", folder + ":/rules:ro", "-w", "/rules", "--user", f"{os.getuid()}:{os.getgid()}",
                    "--entrypoint", "/bin/promtool", "prom/prometheus@sha256:63805ebb8d2b3920190daf1cb14a60871b16fd38bed42b857a3182bc621f4996",
                    "test", "rules", "tests.yml"], check=True)
