# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T22:29:20Z | 20261203152213 |

Compared with the previous run: `hvperf-kvm-1.9.1-20261203T213911Z` (Run ID 20261203143911).

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [vm-density](#vm-density)
  - [vmi-create](#vmi-create)
  - [density metrics](#density-metrics)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

The density ramp passed and stopped at the same point as in the previous run: 24 VMIs (20 in whole batches, plus 4 of the failed batch), then `Unschedulable: 1 Insufficient memory`. Lowering the CPU request to 10m and adding limits changed nothing, because the memory request (90Mi guest plus about 388Mi of overhead and sidecars) is what runs out. Boot-time percentiles came back `NaN` in this run, so there is no boot latency comparison. Cleanup succeeded, and the cluster stayed healthy. Compared with `hvperf-kvm-1.9.1-20261203T213911Z`, 43 minutes earlier: Harvester v1.9.1 in both, but the `hvperf` binary changed (`1.9+38d82d9` to `0.0.1+b0d470d`) and this run used `vm-density.yaml`.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| vm-density | PASS | 2 | 0 | 0 | 2 |

## Failures

No errors.

## vm-density

<details><summary>Parameters</summary>

```
BatchSize=10
BatchWaitTimeout=5m0s
EtcdNamespace=kube-system
MaxVMs=100
NamespaceReadyTimeout=5m0s
VMI={Namespace: Name: RunID: ContainerDisk:quay.io/kubevirt/cirros-container-disk-demo:latest LimitCPU:200m LimitMemory:120Mi RequestCPU:10m RequestMemory:90Mi}
```

</details>

### vmi-create

Result: PASS | Duration: 5m34s

| Resource | Max healthy | Stop reason | Cleanup error |
|---|---|---|---|
| virtualmachineinstances.kubevirt.io | 20 | VMI startup timed out: 6/10 VMIs not Running: timed out waiting for the condition<br>context deadline exceeded<br>launcher pod virt-launcher-20261203152213-density-vmi-25-mq46j: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203152213-density-vmi-29-zg66b: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203152213-density-vmi-24-hmgvp: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203152213-density-vmi-26-jrv7j: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203152213-density-vmi-27-65f9q: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203152213-density-vmi-28-bkkz9: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod. | - |

| Item | This run | Previous run |
|---|---|---|
| VMI requests / limits | 10m CPU, 90Mi / 200m CPU, 120Mi | 100m CPU, 90Mi / no limits |
| QoS class | Burstable (requests below limits) | Burstable |
| Max healthy (whole batches) | 20 | 20 |
| Started in the failed batch | 4 of 10 (`6/10 VMIs not Running`) | 4 of 10 |
| VMIs the node held | 24 | 24 |
| Stop reason | `Insufficient memory` | `Insufficient memory` |
| Cleanup error | none | none |

- **Memory requests are the limit, as before.** The memory request is the same 90Mi, so the launcher pod's memory request is the same, about 478.60Mi (computed from the KubeVirt overhead formula at ratio 1.5; the run does not record it). 11.34 GiB of free memory requests fits about 24 of them, which matches the result.
- **Cutting the CPU request to 10m has no effect here.** At 100m, 24 VMIs requested only 2.4 cores, far below the 4.96 cores left free. CPU was never the limit.
- **The limits keep the VMI Burstable,** because the requests are below the limits. So the Guaranteed overhead (100Mi × 1.5) and the larger sidecar requests do not apply. The 120Mi memory limit only caps the guest; it does not change scheduling.
- **Batch resolution:** 10 VMIs (`BatchSize=10`).
- No OOM-kill or eviction events were found after the run.

### density metrics

Result: PASS | Duration: 0s

Query: `sum by (namespace) (rate(container_cpu_usage_seconds_total{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}[334s]))`

| Labels | Value | Previous | Change |
|---|---|---|---|
| namespace=cattle-monitoring-system | 0.309 cores | 0.308 cores | +0.001 cores |
| namespace=harvester-system | 0.117 cores | 0.117 cores | 0.000 cores |
| namespace=kube-system | 0.451 cores | 0.452 cores | -0.002 cores |
| namespace=longhorn-system | 0.053 cores | 0.051 cores | +0.002 cores |
| namespace=cattle-fleet-local-system | 0.001 cores | 0.002 cores | -0.001 cores |
| namespace=cattle-fleet-system | 0.004 cores | 0.004 cores | 0.000 cores |
| namespace=cattle-system | 0.027 cores | 0.027 cores | +0.001 cores |
| namespace=cattle-capi-system | 0.003 cores | 0.003 cores | 0.000 cores |
| namespace=cattle-turtles-system | 0.002 cores | 0.002 cores | 0.000 cores |
| **Total** node=- | 0.968 cores | 0.966 cores | +0.002 cores |

Query: `avg_over_time((sum by (namespace) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[334s:30s])`

| Labels | Value |
|---|---|
| namespace=cattle-monitoring-system | 1.74 GiB |
| namespace=harvester-system | 3.08 GiB |
| namespace=kube-system | 3.76 GiB |
| namespace=longhorn-system | 0.88 GiB |
| namespace=cattle-fleet-local-system | 0.11 GiB |
| namespace=cattle-fleet-system | 0.29 GiB |
| namespace=cattle-system | 0.89 GiB |
| namespace=cattle-capi-system | 0.06 GiB |
| namespace=cattle-turtles-system | 0.09 GiB |
| **Total** node=- | 10.90 GiB |

_Not in the previous run: the query is new or its text changed._

Query: `sum by (node) (rate(container_cpu_usage_seconds_total{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}[334s]))`

| Labels | Value | Previous | Change |
|---|---|---|---|
| node=isim-dev2 | 0.97 cores | 0.97 cores | +0.002 cores |

Query: `avg_over_time((sum by (node) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[334s:30s])`

| Labels | Value |
|---|---|
| node=isim-dev2 | 10.90 GiB |

_Not in the previous run: the query is new or its text changed._

Query: `avg_over_time((sum(rate(container_cpu_usage_seconds_total{namespace="harvester-system",pod=~"virt-api-.*",container!=""}[2m])))[334s:30s])`

| Labels | Value |
|---|---|
| - | 0.01 cores |

_Not in the previous run: the query is new or its text changed._

Query: `avg_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-api-.*",container!=""}))[334s:30s])`

| Labels | Value |
|---|---|
| - | 0.26 GiB |

_Not in the previous run: the query is new or its text changed._

Query: `max_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-api-.*",container!=""}))[334s:30s])`

| Labels | Value |
|---|---|
| - | 0.28 GiB |

_Not in the previous run: the query is new or its text changed._

Query: `min_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-api-.*",container!=""}))[334s:30s])`

| Labels | Value |
|---|---|
| - | 0.24 GiB |

_Not in the previous run: the query is new or its text changed._

Query: `avg_over_time((sum(rate(container_cpu_usage_seconds_total{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}[2m])))[334s:30s])`

| Labels | Value |
|---|---|
| - | 0.01 cores |

_Not in the previous run: the query is new or its text changed._

Query: `avg_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}))[334s:30s])`

| Labels | Value |
|---|---|
| - | 0.26 GiB |

_Not in the previous run: the query is new or its text changed._

Query: `max_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}))[334s:30s])`

| Labels | Value |
|---|---|
| - | 0.27 GiB |

_Not in the previous run: the query is new or its text changed._

Query: `min_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}))[334s:30s])`

| Labels | Value |
|---|---|
| - | 0.23 GiB |

_Not in the previous run: the query is new or its text changed._

Query: `histogram_quantile(0.50, sum by (le) (rate(kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}[334s])))`

| Labels | Value | Previous |
|---|---|---|
| - | NaN | 10.909090909090908 |

Query: `histogram_quantile(0.95, sum by (le) (rate(kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}[334s])))`

| Labels | Value | Previous |
|---|---|---|
| - | NaN | 19.09090909090909 |

Query: `histogram_quantile(0.99, sum by (le) (rate(kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}[334s])))`

| Labels | Value | Previous |
|---|---|---|
| - | NaN | 19.81818181818182 |

| Metric | This run | Previous run |
|---|---|---|
| System CPU during the ramp | 0.97 cores | 0.97 cores |
| System memory working set during the ramp | 10.90 GiB | 10.64 GiB |
| `virt-api` CPU / memory (avg, min–max) | 0.01 cores / 0.26 GiB (0.24–0.28 GiB) | 0.01 cores / 0.28 GiB (0.22–0.30 GiB) |
| `virt-controller` CPU / memory (avg, min–max) | 0.01 cores / 0.26 GiB (0.23–0.27 GiB) | 0.02 cores / 0.27 GiB (0.26–0.29 GiB) |
| VMI boot time to `Running`, p50 / p95 / p99 | `NaN` | 10.91 s / 19.09 s / 19.82 s |

- **The memory comparisons are missing because of a renderer limitation, not a query change.** The memory queries use a subquery window (`[334s:30s]` here, `[330s:30s]` before). The renderer normalises run-sized windows like `[334s]`, but not subquery windows, so it reports these queries as new. The query text is otherwise identical. The previous values in the table above are taken from the previous run's report.
- System CPU is unchanged, and the system working set is 0.26 GiB higher, a small difference between two runs. It is still above the 7.80 GiB of system memory requests, so the node is committed beyond what is really free.
- **Boot time:** `histogram_quantile` returned `NaN`, which means the histogram had no increase in the 334 s window when hvperf queried it. A Prometheus query run after the run, over the last 20 minutes (which covers only this run), does show the VMIs: `increase()` gives about 26 VMIs reaching `Running` (it extrapolates; the run held 24), about 2 of them within 10 s and all of them within 20 s. That puts p50 between 10 s and 20 s, as in the previous run, but the bucket bounds are too coarse to give a figure. These numbers come from a manual query, not from the hvperf run. Why the run's own query returned `NaN` is not known; check whether hvperf queried before Prometheus scraped the final samples.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run. All density VMIs were deleted, and the test namespace is gone.
