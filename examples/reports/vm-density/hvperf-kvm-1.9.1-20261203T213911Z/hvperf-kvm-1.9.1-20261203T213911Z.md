# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T21:46:08Z | 20261203143911 |

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [vm-density](#vm-density)
  - [vmi-create](#vmi-create)
  - [density metrics](#density-metrics)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

The density ramp passed and stopped on the scheduler's memory limit, not on any cluster fault. The node ran 24 tiny cirros VMIs (20 counted in whole batches, plus 4 from the batch that failed) before new launcher pods were `Unschedulable` with `Insufficient memory`. That count is an upper bound for 90Mi test VMIs; real VMs with more guest memory fit far fewer, about 11.34 GiB of free memory requests divided by each VM's launcher pod request. Cleanup succeeded, and the cluster stayed healthy.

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
VMI={Namespace: Name: RunID: ContainerDisk:quay.io/kubevirt/cirros-container-disk-demo:latest LimitCPU: LimitMemory: RequestCPU:100m RequestMemory:90Mi}
```

</details>

### vmi-create

Result: PASS | Duration: 5m30s

| Resource | Max healthy | Stop reason | Cleanup error |
|---|---|---|---|
| virtualmachineinstances.kubevirt.io | 20 | VMI startup timed out: 6/10 VMIs not Running: timed out waiting for the condition<br>context deadline exceeded<br>launcher pod virt-launcher-20261203143911-density-vmi-24-gzkps: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203143911-density-vmi-28-t7jxh: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203143911-density-vmi-29-s857n: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203143911-density-vmi-25-rl7zw: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203143911-density-vmi-26-ztjq9: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261203143911-density-vmi-27-wxshq: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod. | - |

| Item | Value |
|---|---|
| Max healthy (whole batches) | 20 VMIs |
| Started in the failed batch | 4 of 10 (`6/10 VMIs not Running`) |
| VMIs the node held | 24 |
| Resolution | 10 VMIs (`BatchSize=10`) |
| Stop reason | `Unschedulable: 0/1 nodes are available: 1 Insufficient memory` |
| Cleanup error | none |

- **The limit is memory requests at the scheduler,** not memory use and not CPU. 24 VMIs × 100m is only 2.4 cores, well within the 4.96 cores left free in the footprint run.
- **Per-VMI request (computed, not recorded by the run):** the overhead ratio is 1.5 (the Harvester setting is unset, so its default `1.5` applies; the KubeVirt CR has `1.5`). For the Burstable probe VMI (90Mi guest, 1 vCPU, no graphics device), the overhead is (0.18 + 220 + 8 + 8) Mi × 1.5 = 354.26Mi. The `compute` request is then 444.26Mi, and the whole launcher pod requests about 478.60Mi with the console sidecar (35M) and the containerdisk container (1M).
- **Check:** 19.14 GiB allocatable minus 7.80 GiB of system requests leaves 11.34 GiB, which fits about 24.26 pods of 478.60Mi. That matches the 24 VMIs observed.
- **Real VMs:** to size, divide 11.34 GiB by the VM's launcher pod request. A 2 GiB VM requests at least 2 GiB plus about 360Mi of overhead, so roughly 4 would fit; a Guaranteed (requests equal limits) VM adds another 150Mi of overhead and about 61Mi of sidecar requests.
- **No memory reservation** (see the footprint run): requests can cover the node's full memory. No OOM-kill or eviction events were found after the run.

### density metrics

Result: PASS | Duration: 0s

Query: `sum by (namespace) (rate(container_cpu_usage_seconds_total{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}[330s]))`

| Labels | Value |
|---|---|
| namespace=cattle-monitoring-system | 0.308 cores |
| namespace=harvester-system | 0.117 cores |
| namespace=kube-system | 0.452 cores |
| namespace=longhorn-system | 0.051 cores |
| namespace=cattle-fleet-local-system | 0.002 cores |
| namespace=cattle-fleet-system | 0.004 cores |
| namespace=cattle-system | 0.027 cores |
| namespace=cattle-capi-system | 0.003 cores |
| namespace=cattle-turtles-system | 0.002 cores |
| **Total** node=- | 0.966 cores |

Query: `avg_over_time((sum by (namespace) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[330s:30s])`

| Labels | Value |
|---|---|
| namespace=cattle-monitoring-system | 1.70 GiB |
| namespace=harvester-system | 3.08 GiB |
| namespace=kube-system | 3.51 GiB |
| namespace=longhorn-system | 0.86 GiB |
| namespace=cattle-fleet-local-system | 0.13 GiB |
| namespace=cattle-fleet-system | 0.29 GiB |
| namespace=cattle-system | 0.93 GiB |
| namespace=cattle-capi-system | 0.06 GiB |
| namespace=cattle-turtles-system | 0.08 GiB |
| **Total** node=- | 10.64 GiB |

Query: `sum by (node) (rate(container_cpu_usage_seconds_total{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}[330s]))`

| Labels | Value |
|---|---|
| node=isim-dev2 | 0.97 cores |

Query: `avg_over_time((sum by (node) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[330s:30s])`

| Labels | Value |
|---|---|
| node=isim-dev2 | 10.64 GiB |

Query: `avg_over_time((sum(rate(container_cpu_usage_seconds_total{namespace="harvester-system",pod=~"virt-api-.*",container!=""}[2m])))[330s:30s])`

| Labels | Value |
|---|---|
| - | 0.01 cores |

Query: `avg_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-api-.*",container!=""}))[330s:30s])`

| Labels | Value |
|---|---|
| - | 0.28 GiB |

Query: `max_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-api-.*",container!=""}))[330s:30s])`

| Labels | Value |
|---|---|
| - | 0.30 GiB |

Query: `min_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-api-.*",container!=""}))[330s:30s])`

| Labels | Value |
|---|---|
| - | 0.22 GiB |

Query: `avg_over_time((sum(rate(container_cpu_usage_seconds_total{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}[2m])))[330s:30s])`

| Labels | Value |
|---|---|
| - | 0.02 cores |

Query: `avg_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}))[330s:30s])`

| Labels | Value |
|---|---|
| - | 0.27 GiB |

Query: `max_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}))[330s:30s])`

| Labels | Value |
|---|---|
| - | 0.29 GiB |

Query: `min_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}))[330s:30s])`

| Labels | Value |
|---|---|
| - | 0.26 GiB |

Query: `histogram_quantile(0.50, sum by (le) (rate(kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}[330s])))`

| Labels | Value |
|---|---|
| - | 10.909090909090908 |

Query: `histogram_quantile(0.95, sum by (le) (rate(kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}[330s])))`

| Labels | Value |
|---|---|
| - | 19.09090909090909 |

Query: `histogram_quantile(0.99, sum by (le) (rate(kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}[330s])))`

| Labels | Value |
|---|---|
| - | 19.81818181818182 |

| Metric | Value |
|---|---|
| System CPU during the ramp | 0.97 cores (0.60 cores idle in the footprint run) |
| System memory working set during the ramp | 10.64 GiB (11.16 GiB idle in the footprint run) |
| `virt-api` CPU / memory (avg, min–max) | 0.01 cores / 0.28 GiB (0.22–0.30 GiB) |
| `virt-controller` CPU / memory (avg, min–max) | 0.02 cores / 0.27 GiB (0.26–0.29 GiB) |
| VMI boot time to `Running`, p50 / p95 / p99 | 10.91 s / 19.09 s / 19.82 s |

- The ramp raised system CPU by about 0.37 cores, mostly in `kube-system` (0.45 cores) and `cattle-monitoring-system` (0.31 cores). The KubeVirt control plane stayed small.
- The system working set (10.64 GiB) is above the system memory requests (7.80 GiB). The node is therefore committed beyond what is really free: the scheduler places VMIs by requests while the host has less memory left. Part of the working set is reclaimable page cache. The VMI pods are not in these figures.
- Boot time p50 is 10.91 s. With only 24 VMIs, p95 and p99 rest on one or two VMIs each. Compare boot times across runs only at the same `BatchSize` and VMI spec.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run. All density VMIs were deleted, and the test namespace is gone.
