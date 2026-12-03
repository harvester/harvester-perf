# VM density

> **Maintainers:** this file ships inside the `hvperf` skill, and the agent uses
> it to interpret `vm-density` results. Keep it in step with
> `internal/suites/density`.

## What the suite does

`vm-density` creates containerdisk VMIs in batches of `batchSize` (default 10)
and waits up to `batchWaitTimeout` (default 5 min) for each batch to reach
`Running`. The default VMI is the cheapest possible probe: cirros with 100m CPU
and 90Mi memory, set as requests only (no limits), and no graphics device
(`autoattachGraphicsDevice: false`). Before each batch it checks the cluster,
and it stops at the first of:

- a batch in which not every VMI reaches `Running` in time;
- a node that is not `Ready`, or that has `MemoryPressure`, `DiskPressure` or
  `PIDPressure`;
- etcd not ready;
- a control-plane pod that is not `Running` and Ready, restarts, or disappears;
- `maxVMs`, if set (0 means no cap).

It then deletes every VMI it created. A non-empty `CleanupErr` means cleanup
failed: tell the user which VMIs may be left over.

## Reading the result

The `vmi-create` case has one `CapacityResults` row: `Max healthy` and the stop
reason (`Err`).

- **`Max healthy` counts whole batches only.** It is the number of VMIs after
  the last batch in which every VMI reached `Running`. VMIs of the failed batch
  that did start are not counted. Read the stop reason: `5/10 VMIs not Running`
  means 5 of that batch did start, so the node held `Max healthy + 5` VMIs.
  Report both figures, and say that the batch size sets the resolution.
- **The stop reason names the limit.** Launcher pods that are `Unschedulable`
  with `Insufficient memory`, `Insufficient cpu` or `Too many pods` show which
  resource ran out at the scheduler. A pressure condition or a control-plane
  pod in the stop reason means the cluster became unhealthy first; report that
  as the limit, before any count.
- **The limit is in requests, not in use.** The scheduler places a VMI's
  `virt-launcher` pod by its requests. The count says how many VMIs of the test
  size fit by requests; it is not how many real VMs the node can run.
- **The count is an upper bound.** The probe VMI is as cheap as KubeVirt
  allows without hiding overhead from the scheduler. A real VM costs more per
  VMI: more guest memory, a graphics device for the console, and, if it is QoS
  Guaranteed, the larger overhead and sidecar requests described below. To
  scale the result to a real VM size, compute that VM's launcher pod request
  from [How KubeVirt computes it](#how-kubevirt-computes-it) and divide the
  free memory requests by it.

## Memory overhead per VMI

KubeVirt requests more memory for each VMI than the guest asks for, to cover
the per-VMI infrastructure that wraps the VM process
([KubeVirt node overcommit](https://kubevirt.io/user-guide/compute/node_overcommit/)).
Setting `spec.domain.resources.overcommitGuestOverhead: true` on a VMI drops
that extra request, to raise density.

### How KubeVirt computes it

The `compute` container's memory request is the guest memory plus the
overhead. KubeVirt computes the overhead in `GetMemoryOverhead`
([`pkg/hypervisor/kvm/hypervisorbackend.go`, v1.8.4](https://github.com/kubevirt/kubevirt/blob/v1.8.4/pkg/hypervisor/kvm/hypervisorbackend.go)).
For an amd64 VMI with no extra devices, the overhead is the sum of:

| Item | Size |
|---|---|
| Page tables | guest memory ÷ 512 |
| Fixed processes: virt-launcher-monitor 25Mi, virt-launcher 100Mi, virtlogd 25Mi, virtqemud 40Mi, qemu 30Mi | 220Mi |
| vCPUs (sockets × cores × threads; `maxSockets` does not count) | 8Mi each |
| IOThread | 8Mi |
| Video RAM, unless `devices.autoattachGraphicsDevice: false` | 32Mi |
| CPU and memory requests equal to their limits (QoS Guaranteed), or dedicated CPUs | 100Mi |

Other items add to it when present: exec probes (100Mi plus 10Mi per probe),
TPM (53Mi), SEV (256Mi), VFIO devices (1Gi), arm64 (128Mi) and downward
metrics (1Mi). KubeVirt then multiplies the sum by
`additionalGuestMemoryOverheadRatio`, as its last step. The ratio scales only
the overhead, not the guest memory.

The fixed items do not depend on the guest's size, so for small test VMIs the
overhead is far larger than the guest, and memory requests are usually the
first limit. Limits matter too: a VMI whose CPU and memory requests equal its
limits is QoS Guaranteed, which adds 100Mi before the ratio. The hvperf
default VMI sets no limits, so it is `Burstable` and avoids this item.

### Where the ratio comes from

There is one effective ratio. Harvester's setting
`additional-guest-memory-overhead-ratio` (default `"1.5"`, valid values `""`,
`"0"` and `"1.0"` to `"10.0"`) is copied by Harvester's setting controller
into the KubeVirt CR at `spec.configuration.additionalGuestMemoryOverheadRatio`
(`pkg/controller/master/setting/additional_guest_memory_overhead.go` in
`harvester/harvester`). KubeVirt reads it from there. Harvester's VM mutator
also reads the setting, but only for `VirtualMachine` objects; hvperf creates
bare VMIs, so the mutator does not apply to them. See
[Harvester advanced settings](https://docs.harvesterhci.io/v1.5/advanced/index/)
and [overhead memory of virtual machine](https://docs.harvesterhci.io/v1.9/rancher/resource-quota/#overhead-memory-of-virtual-machine).
Check both values with:

```bash
kubectl get settings.harvesterhci.io additional-guest-memory-overhead-ratio -o jsonpath='{.value}{" default="}{.default}{"\n"}'
kubectl get kubevirt -A -o jsonpath='{.items[0].spec.configuration.additionalGuestMemoryOverheadRatio}{"\n"}'
```

Do not estimate the overhead per VMI from the examples in the Harvester docs;
they are for larger VMs and leave out items such as the QoS Guaranteed
overhead. Quote the launcher pod's requests when the run records them. If it
does not, compute the overhead from the table above and say so.

### Other containers in the launcher pod

The pod's request is more than the `compute` container's. It adds the
`guest-console-log` sidecar (an init container with `restartPolicy: Always`,
which runs for the life of the pod) and one container per containerdisk
volume. Run-once init containers do not add to the pod's request when their
requests are smaller than the sum of the other containers.

The requests of these containers depend on the VMI's QoS class. Observed on
KubeVirt v1.8.4:

| Container | Guaranteed (requests equal limits) | Burstable (no limits) |
|---|---|---|
| `guest-console-log` (sidecar) | request 60M, limit 60M | request 35M, limit 60M |
| containerdisk container (e.g. `volumerootdisk`) | request 40M, limit 40M | request 1M, limit 40M |

So making a VMI Burstable saves memory requests twice: 150 MiB of overhead in
`compute` (100Mi × 1.5) and 64M in these containers.

Without a memory limit, `compute` can use more than its request. The node then
carries any overrun, and with no memory reservation the kernel OOM killer can
act before the kubelet reports `MemoryPressure`. For a cirros probe the
overrun is small; say so if a larger probe VMI is used.

## Requests, use and the memory reservation

- The `density metrics` case reports the memory working set of the system
  namespaces during the ramp. If it is well above what the node's pods request,
  the node is committed beyond what is really free: the scheduler keeps placing
  VMIs by requests while the host has less memory left than that suggests.
  Working set includes active page cache, part of which is reclaimable, so it
  overstates the memory really held. The VMI pods are not in these figures.
- Read this together with `footprint.md`, "allocatable memory equal to
  capacity". With no memory reservation, requests can grow to the node's full
  memory, and the kernel OOM killer can act before the kubelet reports
  `MemoryPressure`. Check for OOM and eviction events after the run.

## Boot latency

`kubevirt_vmi_phase_transition_time_from_creation_seconds` gives p50, p95 and
p99 of the time from VMI creation to `Running`. With few VMIs, p95 and p99
rest on one or two VMIs each; say so. Compare across runs only at the same
`batchSize` and VMI spec (see `METRICS.md`).
