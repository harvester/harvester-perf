# Storage

> **Maintainers:** this file ships inside the `hvperf` skill, and the agent uses
> it to interpret storage results.

## Understanding Kbench Results

Ref: <https://github.com/longhorn/kbench#understanding-the-result>

IOPS: IO operations per second. Higher is better. It's a measurement of how many
IO operations can the device handle in a second, mainly concerning the smaller IO
chunks, e.g. 4k.

Bandwidth: Also called Throughput. Higher is better. It's a measurement of how
many data can the device read/write in a second. It's mainly concering the bigger
IO chunks, e.g. 128k.

Latency: The total time each request spent in the IO path. Lower is better. It's
a measurement of how efficient is the storage system to handle each request. The
data path overhead of a storage system can be expressed as the latency it added
on top of the native storage system (SSD/NVMe).

## Judging Kbench Results

Ref: <https://github.com/longhorn/kbench>

Kbench publishes no absolute pass or fail values for IOPS, bandwidth or
latency, and no acceptable Longhorn overhead. Do not invent thresholds. Judge a
result against a baseline, and use these rules from the kbench README:

- **Baseline:** compare the Longhorn volume with the same test on the node's
  local disk. Without a local baseline, report the figures without calling
  them good or bad, and say that the run has no baseline.
- **Read latency lower than local storage:** not possible for distributed
  storage. Caching inflated the result; rerun with a larger `TestSize`.
- **Write IOPS, bandwidth or latency better than local storage:** "almost
  impossible". This can mean the storage stack is not crash-consistent, for
  example because a write-back cache acknowledges writes before they reach the
  disk. Report it as a finding.
- **Read IOPS or bandwidth higher than local storage:** expected. The storage
  engine can read from replicas on more than one node or disk.
- **Test size:** `TestSize` must be at least 25 times the measured bandwidth,
  for example at least 8 GiB for 323 MiB/s. If it is smaller, caching can
  inflate the results. Check this against the sequential bandwidth figures.
- **CPU idleness:** during the latency tests, CPU idleness must be at least
  40%, or CPU starvation affects the latency. hvperf only measures it when
  `CPUIdleProf` is enabled. If it is `disabled`, say that you cannot check it.

## Longhorn Disks and Volumes on a Node

`lsblk` does not show which disks Longhorn uses. Longhorn lists its disks, with
each disk's path and capacity, in its node resources (`nodes.longhorn.io`).
Match each disk path against the `mountpoints` in the `node-capacity` suite's
`lsblk` output to find its device; `footprint.md` explains the partition labels.
The default disk is `/var/lib/harvester/defaultdisk`, on the `HARV_LH_DEFAULT`
device. `/var/lib/longhorn` is a bind mount on `COS_PERSISTENT`, and holds
Longhorn data only if Longhorn lists it as a disk path.

### Longhorn volumes appear as `sdX` devices

Longhorn attaches each volume to its node as a SCSI disk, such as `sda` or
`sdd`. You can tell them apart from node disks because their `mountpoints` are
CSI paths: `/var/lib/kubelet/plugins/kubernetes.io/csi/driver.longhorn.io/...`
and `/var/lib/kubelet/pods/.../volumes/kubernetes.io~csi/pvc-.../mount`.

- **kbench `Disk util`:** fio's `disk_util` names the device under the test
  file, which is the Longhorn volume, not the node disk. A value near 100%
  shows that the volume always had I/O queued. It does not show whether the
  limit is Longhorn's engine or the disk under it. Do not call the node disk
  the bottleneck on this evidence alone.

## Longhorn Reference Figures

Ref: <https://longhorn.io/docs/latest/best-practices/>

Kbench also works with other CSI drivers. `storage-kbench` uses the storage
class in its `PVCStorageClassName` parameter, or the cluster's default storage
class if that parameter is empty. Find the driver with `kubectl get sc` (the
`PROVISIONER` column). If the provisioner is not `driver.longhorn.io`, this
section does not apply; use only the kbench rules above.

- Longhorn recommends SSD or NVMe disks and 10 Gbps networking between nodes.
  HDDs are verified, but they can make volumes unstable under concurrent I/O
  such as rebuilds and backups.
- For HDDs with the V1 data engine, Longhorn gives 500/250 maximum IOPS per
  volume (1 MiB I/O) and 500/250 MiB/s maximum throughput per volume. Longhorn
  says these are references from its test setup and "should not be treated as
  hard requirements". Do not use them as pass or fail limits.
- Longhorn names latency, not throughput, as the main factor for system
  stability.
