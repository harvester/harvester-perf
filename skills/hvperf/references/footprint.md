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

## Node Disks

The `node disk info` case runs `lsblk -J` on each node. Use it to tell the
node's disks and partitions apart, and to find which device holds a path.

### Partition labels

Harvester's OS installer labels its partitions. Read the `label` field:

| Label | Purpose |
|---|---|
| `COS_GRUB` | Boot partition. |
| `COS_OEM` | OEM configuration, mounted at `/oem`. |
| `COS_RECOVERY` | Recovery system. |
| `COS_STATE` | OS images, mounted at `/run/initramfs/cos-state`. |
| `COS_ACTIVE` | Active OS image, a loop device mounted at `/`. |
| `COS_PERSISTENT` | Persistent data. Harvester bind-mounts many paths from it, including `/var/lib/rancher`, `/var/lib/kubelet`, `/var/lib/longhorn` and `/var/log`. |
| `HARV_LH_DEFAULT` | Harvester's default Longhorn disk, mounted at `/var/lib/harvester/defaultdisk`. |

- **Mount points:** `COS_PERSISTENT` has many bind mounts. Read the
  `mountpoints` field, which is a list with every mount point.
- **Longhorn volumes:** `sdX` devices whose `mountpoints` are CSI paths are
  attached Longhorn volumes, not node disks; see `storage.md`.

### Disk type and model

If the `lsblk` output has the `rota` and `model` fields:

- `rota` `false` (or `0`) means the kernel sees a non-rotational disk, such as
  an SSD or NVMe disk. `true` (or `1`) means a rotational disk (HDD). Longhorn
  recommends SSD or NVMe; see `storage.md`.
- A virtual disk may report a `model` such as `QEMU HARDDISK`, or no model
  (virtio-blk `vdX` disks). Its `rota` value describes the virtual device, not
  the host disk under it. Say so, and do not use it to tell SSD from HDD.
- On a virtual machine, `/sys/block/<vdX>/cache_type` on the node shows the
  write cache mode that the guest sees for a virtio-blk disk.

If the output has no `rota` or `model` field, say that the disk type is not
known.
