---
name: hvperf
description: Run hvperf performance benchmarks against a Harvester cluster and turn the results into a markdown report. Use when the user wants to assess Harvester's system footprint, node capacity, VM density, or etcd/storage/network latency, throughput and bandwidth, or asks whether a cluster can support their workloads, or has `hvperf run` JSON output to report on.
license: Apache-2.0
---

# hvperf

`hvperf` runs benchmark suites against a Harvester cluster. You plan a run with
the user, validate the cluster, execute one step at a time, then render a
report. The suites stress a cluster that may be in production, so **always get
the user's confirmation before `hvperf run`**.

## Prerequisites

- **Binary:** look for `hvperf` on `PATH`. If it is missing, ask the user for its
  path. Check with `hvperf version` (add `--client-only` if the cluster is not
  reachable yet). Every command supports `-h`.
- **Cluster access:** a kubeconfig from `--kubeconfig`, `KUBECONFIG`, or
  `~/.kube/config`. It needs RBAC to create and delete namespaces and workloads,
  and to `exec` into pods. Use the same `--kubeconfig`/`--context` for every
  `hvperf` and `kubectl` command.
- **Tools:** `hvperf tool list` shows the benchmark binaries. If any are missing,
  install them from the tarball shipped next to the binary:
  `hvperf tool install -t ./hvperf-tools-<version>.tar.gz`. `-t` also accepts a URL.
- **kubectl:** used for the cluster name and the health checks below. If it is
  missing, tell the user which checks you could not run.

## Workflow: plan, validate, execute, report

### 1. Plan

1. Run `hvperf list -o json`. Each suite has `name`, `exclusive`, `description`
   and `requirements`. Each requirement has a `name`, a `description` and a
   `missingPolicy`: `fail` means the suite errors without it, `skip` means some of
   its cases are skipped.
2. Ask what workload the user cares about, and map it to suites.
3. Check each requirement of the chosen suites (see [Requirements](#requirements)).
4. Show the plan: suites, order, which are exclusive, rough duration, and each
   requirement that is not met with its effect (`fail` or `skip`). Recommend
   dropping a suite whose `fail` requirement is not met. Wait for confirmation.

Suites run with their default parameters. Only if the user wants to change one:
`hvperf config template > hvperf.yaml`, edit it, check it with
`hvperf config validate -c hvperf.yaml`, and pass `--config hvperf.yaml` to `run`.

### 2. Validate the cluster before every run

- System pods are healthy in `kube-system`, `harvester-system`, `longhorn-system`
  and `cattle-system`. If a suite needs monitoring, also `cattle-monitoring-system`.
- The test namespace from the previous run is gone. The default is
  `harvester-perf-system`; `-n <namespace>` overrides it.

```bash
kubectl get pods -A --no-headers | awk '$4 != "Running" && $4 != "Completed"'
kubectl get ns harvester-perf-system   # must be NotFound before the next run
```

If something is unhealthy, stop and tell the user. Do not start a run on an
unhealthy cluster.

### 3. Execute

- **Exclusive suites:** one per `hvperf run` invocation. `hvperf run` rejects an
  exclusive suite combined with any other suite.
- **Non-exclusive suites:** may share one invocation as a comma-separated list,
  e.g. `hvperf run node-capacity,system-footprint`.
- Always capture JSON, and keep it. It is the input for the report:

```bash
hvperf run <suites> -o json > hvperf-<cluster>-<UTC>.json
```

- Between exclusive runs, repeat step 2: wait for the namespace to be deleted and
  for system pods to be healthy.
- `--keep-alive` keeps the test namespace and workloads for investigation. It only
  works with the default namespace; a custom `-n` namespace is never cleaned up.
  Tell the user they must delete it themselves.

### 4. Check cluster health after the run

Re-run the step 2 checks. You are not responsible for fixing the cluster, but you
**must** tell the user about any control-plane or system pod that is not Ready,
is in `CrashLoopBackOff`, or has restarted during the run
(`kubectl get pods -A --sort-by='.status.containerStatuses[0].restartCount'`).
Put the findings in the report's "Cluster health after the run" section.

### 5. Report

1. Get the cluster name:
   `kubectl config view --minify -o jsonpath='{.clusters[0].name}'`.
2. Render the skeleton. It builds the summary, failures and per-case tables:

   ```bash
   python3 scripts/render_report.py hvperf-<cluster>-<UTC>.json --cluster <cluster> \
     > hvperf-<cluster>-<UTC>.md
   ```

   Name both files `hvperf-<cluster>-<YYYYMMDDTHHMMSSZ>` (UTC, no colons).
3. Fill in every `<!-- ... -->` marker, then delete the marker:
   - **Summary verdict:** 2-4 sentences for an operator. Is the cluster fit for
     the workload the user described? Lead with failures.
   - **Each `<!-- interpretation -->`:** what the numbers mean in plain language,
     and whether they look healthy. Pull the key figures out of raw stdout (netperf,
     iperf3, kbench, etcd benchmark) into a short table. Leave the raw output in
     its `<details>` block for developers.
   - Interpret with [references/METRICS.md](references/METRICS.md). It explains each metric and
     what good and bad values look like. Do not invent thresholds it does not give.
4. Tell the user where the `.md` and `.json` files are.

Do not edit the script's tables by hand. If they are wrong, fix
`scripts/render_report.py` or `assets/report-template.md` instead.

## Reading results

`hvperf run -o json` returns an array of suite results. Each has `Name`, `RunID`,
`Params`, `Err` and `Results` (the cases). Each case has `CaseName`, `State`
(`PASS`, `ERROR`, `SKIP`, `UNKNOWN`), `Err`, and any of `CmdResults`,
`MetricResults`, `PodLogResults`, `K8sResourceResults` and `CapacityResults`.

Errors sit at different levels, and the report groups them by level:

| Level | Meaning |
|---|---|
| Suite `Err` | The suite failed outside any case, such as setup or cleanup. |
| Case `Err` | The case failed outside a single command or query. On a `SKIP` case it is the skip reason, not a failure. |
| `CmdResults[].Err` | One command in a helper pod failed. |
| `MetricResults[].Err` | One Prometheus query failed. |
| `PodLogResults[].Err` | Reading one pod's logs failed. |
| `K8sResourceResults[].Err` | One Kubernetes resource query failed. |
| `CapacityResults[].CleanupErr` | Cleanup after a density ramp failed. `CapacityResults[].Err` alone is only why the ramp stopped. |

`SKIP` means the environment did not allow the case, such as a missing add-on. It
is not a cluster fault. Say what the user must enable to run it.

## Requirements

How to check the requirements `hvperf list` reports. If a name is not listed
here, read its `description` and ask the user how to check it.

| Requirement | How to check |
|---|---|
| `monitoring-addon-required`, `monitoring-addon-optional` | `kubectl get addons.harvesterhci.io rancher-monitoring -n cattle-monitoring-system -o jsonpath='{.spec.enabled}'` prints `true`. |
| `rke2-etcd-metrics-enabled` | The RKE2 server config sets `etcd-expose-metrics: true`. You cannot read it from the API; ask the user. |
| `etcd-ready` | `kubectl get pods -n kube-system -l component=etcd` shows every pod Ready. |
| `kbench-pod-min-4-cpus` | At least one node has 4 allocatable CPUs free: `kubectl describe nodes`, "Allocated resources". |
| `pod-exec-allowed` | `kubectl auth can-i create pods/exec -n <namespace>` prints `yes`. |

## Gotchas

- `storage-kbench` can take about 12 minutes.
- Exclusive suites (`density`, `etcd-benchmark`, `network-benchmark`,
  `storage-kbench`) stress the cluster. Never run them together, and never
  without confirmation.
