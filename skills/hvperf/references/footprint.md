# Footprint

> **Maintainers:** this file ships inside the `hvperf` skill, and the agent uses
> it to interpret `system-footprint` and `node-capacity` results.

## Where KubeVirt and CDI are counted

Harvester runs KubeVirt (`virt-api`, `virt-controller`, `virt-handler`,
`virt-operator`) and CDI (`cdi-apiserver`, `cdi-deployment`, `cdi-operator`,
`cdi-uploadproxy`) in the `harvester-system` namespace. Their CPU, memory and
requests are therefore included in the `harvester-system` rows.

`virt-launcher` pods run in each VM's own namespace, not in `harvester-system`.
The per-VM overhead is therefore not part of these results.

## Node reservations: allocatable versus capacity

`node-capacity` reports both `capacity` and `allocatable` for CPU and memory, in
the `node os info` case. `system-footprint` reports `kube_node_status_allocatable`.
The kubelet computes:

```text
allocatable = capacity - kube-reserved - system-reserved - eviction threshold
```

The difference between capacity and allocatable is what the node holds back for
the host OS and Kubernetes daemons (kubelet, containerd), outside any pod.

### Watch for: allocatable memory equal to capacity

If `memory.allocatable` equals `memory.capacity`, the node reserves no memory:
`kube-reserved`, `system-reserved` and the hard eviction threshold for memory are
all unset. Report this every time you see it, with these effects:

- The scheduler can commit all of the node's memory to pods and VMs, even though
  the host OS, kubelet and containerd already use part of it.
- Do not subtract the system pods' working set from host memory in use
  (`MemTotal - MemAvailable`) to estimate memory outside pods. Working set
  includes active page cache, which `MemAvailable` counts as reclaimable, so
  the two are not comparable. The gap can look close to zero, or even negative.
  Report `MemAvailable` as the memory left for VMs.
- Under memory pressure, the kernel OOM killer can act before the kubelet evicts
  anything. It may kill a system pod or a VM's `virt-launcher` process instead
  of a lower-priority workload.

Do not suggest a reservation size; this file gives no sizing rule. Tell the user
to check the kubelet arguments in the RKE2 config (`kubelet-arg` with
`kube-reserved`, `system-reserved` or `eviction-hard`). You cannot read them
from the API.

A CPU difference (for example capacity 12, allocatable 11.01) with no memory
difference means only CPU is reserved. That is the same finding: report it.
