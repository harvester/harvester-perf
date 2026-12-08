# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-08T23:43:21Z | 20261208163625 |

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [vm-density](#vm-density)
  - [vmi-create](#vmi-create)
  - [density metrics](#density-metrics)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

Both cases passed. The node ran 20 probe VMIs in full batches, and 24 in total when the 4 VMIs that started in the failed third batch are counted. The ramp stopped because memory requests ran out: the scheduler reported `Insufficient memory`. No node pressure condition, control-plane failure or system pod restart was the cause. The probe VMI is the smallest possible (cirros, 100m CPU, 90Mi), so 24 is an upper bound; real VMs will fit far fewer. The boot latency queries returned `NaN`, so this run has no boot latency figures.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| vm-density | PASS | 2 | 0 | 0 | 2 |

## Failures

No errors.

## vm-density

<details><summary>Parameters</summary>

```
EtcdNamespace=kube-system
EtcdReadyTimeout=5m0s
JobActiveDeadline=1h0m0s
JobPodImageName=registry.suse.com/bci/bci-base
JobPodImageTag=15.7
JobPodNode=
JobPodTTLAfterFinished=5m0s
JobPodReadyTimeout=1h0m0s
JobSuspend=false
LonghornNamespace=longhorn-system
MonitoringAddonName=rancher-monitoring
MonitoringNamespace=cattle-monitoring-system
MonitoringPodMonitorScrapeInterval=10s
MonitoringWaitPodMonitorTimeout=10m0s
NamespaceReadyTimeout=5m0s
PrimaryContainerName=hvperf
BatchSize=10
BatchWaitTimeout=5m0s
MaxVMs=100
VMI={Namespace: Name: RunID: ContainerDisk:quay.io/kubevirt/cirros-container-disk-demo:latest LimitCPU: LimitMemory: RequestCPU:100m RequestMemory:90Mi}
```

</details>

### vmi-create

Result: PASS | Duration: 5m31s

| Resource | Max healthy | Stop reason | Cleanup error |
|---|---|---|---|
| virtualmachineinstances.kubevirt.io | 20 | VMI startup timed out: 6/10 VMIs not Running: timed out waiting for the condition<br>context deadline exceeded<br>launcher pod virt-launcher-20261208163625-density-vmi-23-kksd9: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261208163625-density-vmi-26-r4t9g: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261208163625-density-vmi-27-pz7gx: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261208163625-density-vmi-29-wnvjz: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261208163625-density-vmi-25-5pvvd: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod.<br>launcher pod virt-launcher-20261208163625-density-vmi-28-dztwx: Unschedulable: 0/1 nodes are available: 1 Insufficient memory. no new claims to deallocate, preemption: 0/1 nodes are available: 1 No preemption victims found for incoming pod. | - |

| Figure | Value |
|---|---|
| Probe VMI | cirros containerdisk, request 100m CPU / 90Mi, no limits (Burstable) |
| Batch size / wait | 10 / 5m0s, `MaxVMs` 100 |
| Max healthy (whole batches) | 20 |
| Running when stopped | 24 (20 + 4 of the third batch's 10) |
| Limit | memory requests: `0/1 nodes are available: 1 Insufficient memory` for 6 launcher pods |
| Cleanup | no error; no VMIs left after the run |

**Why 24.** The run did not record the launcher pods' requests, so this is computed from KubeVirt's formula in `vm-density.md`, with the overhead ratio 1.5 (Harvester setting at its default, and the KubeVirt CR also at 1.5):

| Part | Memory request |
|---|---|
| Guest | 90Mi |
| Overhead: (page tables 0.18Mi + fixed 220Mi + 1 vCPU 8Mi + IOThread 8Mi) × 1.5 | 354.27Mi |
| `guest-console-log` sidecar (Burstable) | 35M (33.38Mi) |
| containerdisk container (Burstable) | 1M (0.95Mi) |
| **Per launcher pod** | **about 478.60Mi** |

The memory left unrequested before the run was 19.14 - 7.80 = 11.34 GiB, as measured in the footprint run. 11.34 GiB / 478.60Mi ≈ 24.3, which matches the 24 VMIs that started. The overhead (354.27Mi) is about 4 times the guest memory, so for small VMs it dominates. CPU was not the limit: 24 × 100m = 2.4 cores, against about 4.96 cores unrequested.

The resolution is 10 VMIs (the batch size). To size real VMs, compute their launcher pod request with the same formula and divide 11.34 GiB by it. For example, a VM with 2 GiB of guest memory, 2 vCPUs and a graphics device needs about 2.4 GiB, so about 4 of them fit.

### density metrics

Result: PASS | Duration: 0s

Query: `sum by (namespace) (rate(container_cpu_usage_seconds_total{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}[331s]))`

| Labels | Value |
|---|---|
| namespace=cattle-monitoring-system | 0.306 cores |
| namespace=harvester-system | 0.117 cores |
| namespace=kube-system | 0.473 cores |
| namespace=longhorn-system | 0.059 cores |
| namespace=cattle-fleet-local-system | 0.001 cores |
| namespace=cattle-fleet-system | 0.005 cores |
| namespace=cattle-system | 0.033 cores |
| namespace=cattle-capi-system | 0.003 cores |
| namespace=cattle-turtles-system | 0.002 cores |
| **Total** node=- | 0.999 cores |

Query: `avg_over_time((sum by (namespace) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[331s:30s])`

| Labels | Value |
|---|---|
| namespace=cattle-monitoring-system | 1.83 GiB |
| namespace=harvester-system | 2.82 GiB |
| namespace=kube-system | 3.56 GiB |
| namespace=longhorn-system | 0.82 GiB |
| namespace=cattle-fleet-local-system | 0.20 GiB |
| namespace=cattle-fleet-system | 0.34 GiB |
| namespace=cattle-system | 1.18 GiB |
| namespace=cattle-capi-system | 0.07 GiB |
| namespace=cattle-turtles-system | 0.09 GiB |
| **Total** node=- | 10.91 GiB |

Query: `sum by (node) (rate(container_cpu_usage_seconds_total{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}[331s]))`

| Labels | Value |
|---|---|
| node=isim-dev2 | 1.00 cores |

Query: `avg_over_time((sum by (node) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[331s:30s])`

| Labels | Value |
|---|---|
| node=isim-dev2 | 10.91 GiB |

Query: `avg_over_time((sum(rate(container_cpu_usage_seconds_total{namespace="harvester-system",pod=~"virt-api-.*",container!=""}[2m])))[331s:30s])`

| Labels | Value |
|---|---|
| - | 0.01 cores |

Query: `avg_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-api-.*",container!=""}))[331s:30s])`

| Labels | Value |
|---|---|
| - | 0.25 GiB |

Query: `max_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-api-.*",container!=""}))[331s:30s])`

| Labels | Value |
|---|---|
| - | 0.27 GiB |

Query: `min_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-api-.*",container!=""}))[331s:30s])`

| Labels | Value |
|---|---|
| - | 0.23 GiB |

Query: `avg_over_time((sum(rate(container_cpu_usage_seconds_total{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}[2m])))[331s:30s])`

| Labels | Value |
|---|---|
| - | 0.02 cores |

Query: `avg_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}))[331s:30s])`

| Labels | Value |
|---|---|
| - | 0.26 GiB |

Query: `max_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}))[331s:30s])`

| Labels | Value |
|---|---|
| - | 0.27 GiB |

Query: `min_over_time((sum(container_memory_working_set_bytes{namespace="harvester-system",pod=~"virt-controller-.*",container!=""}))[331s:30s])`

| Labels | Value |
|---|---|
| - | 0.26 GiB |

Query: `histogram_quantile(0.50, sum by (le) (rate(kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}[331s])))`

| Labels | Value |
|---|---|
| - | NaN |

Query: `histogram_quantile(0.95, sum by (le) (rate(kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}[331s])))`

| Labels | Value |
|---|---|
| - | NaN |

Query: `histogram_quantile(0.99, sum by (le) (rate(kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}[331s])))`

| Labels | Value |
|---|---|
| - | NaN |

- **System working set during the ramp:** 10.91 GiB, against 7.80 GiB requested by the system namespaces, so the system pods use 3.11 GiB more than they request. The scheduler filled the rest of allocatable with VMI requests (about 24 × 478.60Mi ≈ 11.22 GiB). Requests then reached about 19 GiB, about all of the 19.14 GiB on the node, while the system pods alone held 10.91 GiB of working set. Working set includes reclaimable page cache, so this overstates the real use. But the node has no memory reservation (see the footprint report), so it was committed beyond what was really free. No OOM or eviction events were found after the run, and the node did not report `MemoryPressure`. The cirros probes use little of their requests, so the overrun was small here. Real VMs that use their guest memory would not have this slack.
- **System CPU during the ramp:** 1.00 cores, compared with 0.62 cores at idle in the footprint run. `kube-system` (0.47 cores) and `cattle-monitoring-system` (0.31 cores) grew the most. `virt-api` and `virt-controller` stayed small (0.01 and 0.02 cores, about 0.25 GiB each) and steady.
- **Boot latency:** p50, p95 and p99 of `kubevirt_vmi_phase_transition_time_from_creation_seconds` all returned `NaN`. The histogram had no increase in the 331 s window, even though 24 VMIs reached `Running`. Either Prometheus did not scrape the metric, or its series were gone when the query ran. This run therefore has no boot latency figures.

## Cluster health after the run

All healthy. After the run, every pod in the system namespaces was Running or Completed and fully Ready. No system pod restarted or was replaced during the run. No VMIs were left over, and no OOM or eviction events were found.
