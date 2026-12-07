---
name: hvperf
description: Run hvperf performance benchmarks against a Harvester cluster and turn the results into a markdown report. Use when the user wants to assess Harvester's system footprint, node capacity, virtual machine (VM) density, maximum number of virtual machines, or etcd/storage/network latency, throughput and bandwidth, or asks whether a cluster can support their workloads, or has `hvperf run` JSON output to report on.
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
- **Source checkout:** in the `harvester-perf` repo, do not build `hvperf` and run
  it directly (`make go/build`, then `./dist/hvperf run ...`). Run every benchmark
  through this skill's workflow, so that no plan, validation or confirmation step
  is skipped.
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
2. Ask what workload the user cares about, and map it to suites. "Footprint"
   means two suites: `system-footprint` and `node-capacity`.
3. Check each requirement of the chosen suites (see [Requirements](#requirements)).
4. Show the plan: suites, order, which are exclusive, rough duration, and each
   requirement that is not met with its effect (`fail` or `skip`). Recommend
   dropping a suite whose `fail` requirement is not met. Wait for confirmation.

Suites run with their default parameters. To override them, the user may give
you the path to a YAML config file. Do not write or edit the config file
yourself; use the path the user gives you.

- Use one config file per `hvperf run`. Ask which file goes with which run.
- Each top-level key must be a suite name from `hvperf list -o json`, or
  `global`. `hvperf run` fails if a top-level key is not `global` or a registered
  suite name. An unknown key under a section fails when that suite starts,
  after earlier suites have run.
- Check the file, then pass it to the run:

  ```bash
  hvperf config validate -c <filepath>
  hvperf run <suites> --config=<filepath> -o json > "$out/hvperf-<cluster>-<UTC>.json"
  ```

- `config validate` checks the file against every suite's schema, not against
  this run. It checks section names and the keys directly under each section.
  It does not check nested keys or value types, so `hvperf run` can still fail
  on a file that passed. If `hvperf run` fails with `unknown configuration keys`
  or `has invalid keys`, stop and tell the user; do not edit the file.

### 2. Validate the cluster before every run

- The `harvester-system` namespace exists. If it does not, the cluster is
  probably not a Harvester cluster. Warn the user that some suites may fail, and
  continue only if the user confirms.
- System pods are healthy in `kube-system`, `harvester-system`, `longhorn-system`
  and `cattle-system`. If a suite needs monitoring, also `cattle-monitoring-system`.
- The test namespace from the previous run is gone. The default is
  `harvester-perf-system`; `-n <namespace>` overrides it.

```bash
kubectl get ns harvester-system        # NotFound: probably not Harvester, warn
kubectl get pods -A --no-headers | grep -vwE 'Running|Completed'   # no output: healthy
kubectl get ns harvester-perf-system   # must be NotFound before the next run
```

If the test namespace is still `Terminating`, wait for it to be deleted before
the next run:

```bash
kubectl wait --for=delete ns/harvester-perf-system --timeout=300s
```

If the wait times out, stop and tell the user. Do not delete the namespace or
its finalizers yourself.

If something is unhealthy, stop and tell the user. Do not start a run on an
unhealthy cluster.

Do not bring up pod restarts before a run, in this step or in the plan.
Restarts from before the run are not findings; step 4 reports only the
restarts that happen during the run.

### 3. Execute

- **Exclusive suites:** one per `hvperf run` invocation. `hvperf run` rejects an
  exclusive suite combined with any other suite.
- **Non-exclusive suites:** may share one invocation as a comma-separated list,
  e.g. `hvperf run node-capacity,system-footprint`.
- Before each `hvperf run`, create a new artifact folder for that run:
  `hvperf-<cluster>-<YYYYMMDDTHHMMSSZ>/` (UTC, no colons, taken when the run
  starts; get `<cluster>` as in step 5). One run means one folder, including
  each exclusive run; never reuse a folder from an earlier run. Write every
  artifact of the run (JSON, stderr, report) into its folder, and use the same
  `<UTC>` for the folder and its files. Do not write artifacts anywhere else.
- Always capture JSON and stderr, and keep both. JSON is the input for the
  report. Stderr has the per-case progress and timings, and is the first place
  to look when a case hangs or fails:

```bash
out=hvperf-<cluster>-<UTC>          # the artifact folder
mkdir -p "$out"
printf '{"session":"%s","cluster":"%s","suites":"%s","started":"%s","hvperf":"%s","harvester":"%s"}\n' \
  "${CLAUDE_CODE_SESSION_ID:-unknown}" <cluster> <suites> <UTC> \
  "$(hvperf version --client-only | sed -n 's/^Client version: //p')" \
  "$(kubectl get settings.harvesterhci.io server-version -o jsonpath='{.value}')" \
  > "$out/hvperf-run.json"
kubectl get pods -A --no-headers \
  -o 'custom-columns=NS:.metadata.namespace,NAME:.metadata.name,RESTARTS:.status.containerStatuses[*].restartCount' \
  > "$out/restarts-before.txt"
hvperf run <suites> -o json > "$out/hvperf-<cluster>-<UTC>.json" \
  2> "$out/hvperf-<cluster>-<UTC>.stderr"
```

- `hvperf-run.json` marks which conversation created the folder, and records
  the `hvperf` client version and the Harvester server version. Step 5 uses it
  to find earlier runs to compare against, and to tell whether the binary or
  Harvester changed between them. If `harvester` is empty, the
  `server-version` setting was not readable; continue, and say so in the
  report. Write it before
  the run, so a failed run is marked too. Never edit the marker of an existing
  folder.
- `restarts-before.txt` is a snapshot of every pod's restart counts, one count
  per container. Step 4 diffs against it to find the restarts that happened
  during the run. Take it right before `hvperf run`, and do not mention it to
  the user.

- Between exclusive runs, repeat step 2: wait for the namespace to be deleted and
  for system pods to be healthy.
- `--keep-alive` keeps the test namespace and workloads for investigation. It only
  works with the default namespace; a custom `-n` namespace is never cleaned up.
  Tell the user they must delete it themselves.

#### Cancel a run

Cancel a run only when the user asks. Then:

1. Stop the `hvperf run` process (for example, stop the background task, or
   send it SIGINT or SIGTERM). Do not delete test resources yourself; `hvperf`
   cleans up the test namespace when it stops. With `--keep-alive` or a custom
   `-n` namespace it does not; tell the user they must delete it themselves. The run's JSON still gets
   written, and its cases show `ERROR` (e.g. `job not completed: timed out
   waiting for the condition`). That is the cancel, not a cluster fault.
2. Wait for the test namespace to be deleted, with the `kubectl wait` command
   in step 2. If the wait times out, stop and tell the user.
3. Do the step 4 health checks, except the restart check. Do not report pod
   restarts for a cancelled run.

Keep the artifact folder of the cancelled run, and do not render a report for
it unless the user asks. Do not use it as the N-1 run in a comparison.

### 4. Check cluster health after the run

First wait for the test namespace to be deleted. Until it is deleted, its
helper pods show as `Terminating` and the pod health check reports them:

```bash
kubectl wait --for=delete ns/harvester-perf-system --timeout=300s
```

If the wait times out, stop and tell the user, as in step 2. Then re-run the
step 2 checks. You are not responsible for fixing the cluster, but you
**must** tell the user about any control-plane or system pod that is not Ready,
is in `CrashLoopBackOff`, or has restarted during the run.
Put the findings in the report's "Cluster health after the run" section.

Only restarts in these system namespaces matter: `cattle-capi-system`,
`cattle-fleet-local-system`, `cattle-fleet-system`, `cattle-monitoring-system`,
`cattle-system`, `cattle-turtles-system`, `fleet-local`, `harvester-system`,
`kube-system` and `longhorn-system`. Do not report restarts in any other
namespace, such as VM namespaces or the test namespace.

To find the restarts that happened during the run, diff the snapshot from
step 3 against the current counts, filtered to the system namespaces:

```bash
sys='^(cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system) '
diff <(grep -E "$sys" "$out/restarts-before.txt") <(kubectl get pods -A --no-headers \
  -o 'custom-columns=NS:.metadata.namespace,NAME:.metadata.name,RESTARTS:.status.containerStatuses[*].restartCount' \
  | grep -E "$sys")
```

- No output: no pod restarted during the run.
- A pod whose count went up restarted during the run. Report it.
- A pod that is only in the old or only in the new list was deleted or
  replaced during the run (e.g. a new ReplicaSet pod). Report it as replaced,
  not as a restart.
- Report only what the diff shows. Do not report the total restart counts:
  they include restarts from before the run.

### 5. Report

1. Get the cluster name:
   `kubectl config view --minify -o jsonpath='{.clusters[0].name}'`.
2. Render the skeleton. It builds the summary, failures and per-case tables.
   Paths in this skill (`scripts/`, `references/`, `assets/`) are relative to
   the skill base directory, not to the working directory. Artifact folders are
   in the working directory, so use the script's absolute path, for example
   `python3 <skill base dir>/scripts/render_report.py ...`:

   ```bash
   python3 scripts/render_report.py "$out/hvperf-<cluster>-<UTC>.json" --cluster <cluster> \
     > "$out/hvperf-<cluster>-<UTC>.md"
   ```

   Name both files `hvperf-<cluster>-<YYYYMMDDTHHMMSSZ>` (UTC, no colons), and
   keep both in the artifact folder from step 3.

   The script adds a **Contents** section after the header, with links to
   every `##` and `###` heading it renders. Do not add, remove or rename
   headings when you fill in the report, or the links break.

   For CPU and memory queries, the script already converts values to cores and
   GiB. It adds a **Total** row per node to per-namespace queries, and a
   `% of allocatable` column when the run includes `kube_node_status_allocatable`.
   For `storage-kbench`, it adds a fio summary table to each case with fio
   output: IOPS, bandwidth, mean and p99 latency, and disk utilisation per
   test. For `etcd-benchmark`, it adds an etcd benchmark summary table to each
   case with `--report-perfdash` output: p50, p90 and p99 latency per
   operation, range consistency and client count. For `network-benchmark`, it
   adds a network summary table to each netperf and iperf3 case: the test
   settings (length or duration, message size, protocol and streams), then
   throughput, latency percentiles, calls per second, retransmissions, datagram
   loss, jitter and CPU, as the tool reports them. Quote those figures; do not
   recompute them from the raw JSON. Other metrics stay raw.

   `--previous` is optional. Leave it out when there is no N-1 run in this
   conversation, or when the user does not want a comparison; the report then
   has no comparison header and no `Previous` or `Change` columns. If there is
   an N-1 run to compare with (see **Compare with earlier runs** below), pass
   its JSON with `--previous`:

   ```bash
   python3 scripts/render_report.py "$out/hvperf-<cluster>-<UTC>.json" --cluster <cluster> \
     --previous "<N-1 folder>/<N-1 folder>.json" > "$out/hvperf-<cluster>-<UTC>.md"
   ```

   The script then names the N-1 folder in the report header. It adds
   `Previous` and `Change` columns to every metric table, matched by query text
   and labels, and a `Previous` column to node attribute tables. Before it
   matches query text, it replaces run-specific parts: the PVC name and a
   range window sized to the run, such as `[918s]` or `[1m25s]`. A window with
   zero seconds, such as `[5m0s]`, is a suite parameter and must match exactly.
   In the fio, etcd benchmark and network
   summaries, each metric cell shows `value (previous, change %)`, matched by
   test (and direction, for fio; by row, for network). In the network summary,
   the settings rows show `value (previous)`; when they differ, the two runs
   are not like-for-like, so say so before quoting any change. Rows that only
   one run has show `not measured`. A query with no match in N-1 gets a note
   that its text changed or is new.
3. Fill in every `<!-- ... -->` marker, then delete the marker:
   - **Summary verdict:** 2-4 sentences for an operator. Is the cluster fit for
     the workload the user described? Lead with failures.
   - **Each `<!-- interpretation -->`:** what the numbers mean in plain language,
     and whether they look healthy. Pull the key figures out of raw stdout (netperf,
     iperf3, kbench, etcd benchmark) into a short table. Leave the raw output in
     its `<details>` block for developers.
   - **Numbers you write:** round fractional values to 2 decimal places, or 3 if
     2 would show `0.00` or hide a difference between values being compared
     (e.g. `0.0042 s` becomes `0.004 s`, not `0.00 s`). Keep the unit. Use the
     same precision for values in the same table column.
   - **Compare with earlier runs:** by default, compare only the latest artifact
     folder (N) with the previous folder that has a run of the same suite (N-1),
     and only if this conversation created both. Read the JSON in the N-1
     folder; do not rely on memory.
     - A folder belongs to this conversation if the `session` in its
       `hvperf-run.json` equals `CLAUDE_CODE_SESSION_ID`. Check the markers;
       do not rely on remembering which folders you created. List the
       candidates with:

       ```bash
       grep -l "\"session\":\"${CLAUDE_CODE_SESSION_ID}\"" hvperf-*/hvperf-run.json
       ```

     - If `CLAUDE_CODE_SESSION_ID` is not set (another agent harness), fall
       back to the folders you remember creating in this conversation.
     - A folder with no marker, or with `"session":"unknown"`, counts as older.
     - If the working directory has older `hvperf-*` artifact folders from
       other conversations, do not compare against them automatically. List
       them (folder name, cluster, suites) and ask the user whether they want a
       comparison. In the same question, tell the user that a comparison is most
       accurate and efficient when both sets of artifacts come from the same
       cluster. A comparison across two clusters is possible, but differences in
       hardware, node count and add-ons can add noise.
     - A comparison across clusters is allowed if the user asks for it. Label
       it as such in the report, and do not call any difference growth or a
       regression.
     - Take the previous values and changes from the `Previous` and `Change`
       columns that `--previous` renders; do not compute them yourself. Name the
       N-1 artifact folder in the text. If you add your own table that combines
       rows (e.g. two namespaces in one row), sum the unrounded values from the
       JSON, then round.
     - Say how far apart the runs were, and what else changed between them.
       Take the `hvperf` and Harvester versions from both folders'
       `hvperf-run.json`; if a marker has no such field, write that the
       version is unknown. A Harvester upgrade between runs changes the
       measured system, so report it before any other change. Also
       compare suite parameters, query text (the script flags queries that
       changed) and cluster state.
     - Split each change into what the measurement change explains (e.g. a new
       namespace in the query filter) and what is like-for-like growth on the
       same scope. Give both figures. Compare only like-for-like values when
       calling something growth or a regression.
     - Two runs show a difference, not a trend. Do not call it a regression
       unless the user says the earlier run is their baseline.
     - Mention the comparison in the summary verdict only when it changes the
       conclusion.
   - Interpret with [references/METRICS.md](references/METRICS.md). It explains each metric and
     what good and bad values look like. Do not invent thresholds it does not give.
     For `system-footprint` and `node-capacity`, also read
     [references/footprint.md](references/footprint.md). For `storage-kbench`,
     also read [references/storage.md](references/storage.md). For
     `etcd-benchmark`, also read [references/etcd.md](references/etcd.md). For
     `vm-density`, also read [references/vm-density.md](references/vm-density.md).
     For `network-benchmark`, also read [references/network.md](references/network.md).
4. Tell the user the path of the artifact folder.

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

- `storage-kbench` takes about 12 to 20 minutes. With `Mode=full`, fio runs 6
  tests, and each one has a 60 s ramp and a 60 s run, so the fio time is
  always about 12 minutes. The rest of the time depends on `TestSize` (default
  `30G`): kbench writes a file of that size before the tests start, so the run
  takes longer with a larger `TestSize` or a slower disk. A run on one node
  with a virtual disk took 15m23s with the default `TestSize`. Give the user a
  range, not a single figure.
- Exclusive suites (`density`, `etcd-benchmark`, `network-benchmark`,
  `storage-kbench`) stress the cluster. Never run them together, and never
  without confirmation.
