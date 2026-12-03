# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T21:17:50Z | 20261203141701 |

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [system-footprint](#system-footprint)
  - [per-namespace resource usage](#per-namespace-resource-usage)
  - [per-namespace resource requests](#per-namespace-resource-requests)
  - [host memory](#host-memory)
  - [node allocatable resources](#node-allocatable-resources)
- [node-capacity](#node-capacity)
  - [node os info](#node-os-info)
  - [node disk info](#node-disk-info)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

The footprint run passed all 6 cases. The node is a single VM (12 vCPU, 19.14 GiB RAM, virtual disks). Harvester's idle system pods already take a large share of it: they use 11.16 GiB working set (58.30% of allocatable memory) and request 6.05 cores (54.96% of allocatable CPU). That leaves about 4.96 schedulable cores and 7.18 GiB `MemAvailable` for VMs, so this is fit for a small lab VM workload, not for production density. The node reserves no memory (allocatable equals capacity), so memory pressure from VMs can trigger the kernel OOM killer before the kubelet evicts anything.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| system-footprint | PASS | 4 | 0 | 0 | 4 |
| node-capacity | PASS | 2 | 0 | 0 | 2 |

## Failures

No errors.

## system-footprint

### per-namespace resource usage

Result: PASS | Duration: 0s

Query: `sum by (namespace, node) (rate(container_cpu_usage_seconds_total{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}[5m]))`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=cattle-monitoring-system, node=isim-dev2 | 0.227 cores | 2.07% |
| namespace=harvester-system, node=isim-dev2 | 0.050 cores | 0.46% |
| namespace=kube-system, node=isim-dev2 | 0.251 cores | 2.28% |
| namespace=longhorn-system, node=isim-dev2 | 0.042 cores | 0.38% |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.001 cores | 0.01% |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.004 cores | 0.04% |
| namespace=cattle-system, node=isim-dev2 | 0.022 cores | 0.20% |
| namespace=cattle-capi-system, node=isim-dev2 | 0.003 cores | 0.03% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.002 cores | 0.02% |
| **Total** node=isim-dev2 | 0.603 cores | 5.48% |

Query: `avg_over_time((sum by (namespace, node) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[5m:30s])`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.82 GiB | 9.52% |
| namespace=harvester-system, node=isim-dev2 | 3.05 GiB | 15.92% |
| namespace=kube-system, node=isim-dev2 | 3.60 GiB | 18.81% |
| namespace=longhorn-system, node=isim-dev2 | 0.84 GiB | 4.38% |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.20 GiB | 1.05% |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.28 GiB | 1.46% |
| namespace=cattle-system, node=isim-dev2 | 1.23 GiB | 6.45% |
| namespace=cattle-capi-system, node=isim-dev2 | 0.06 GiB | 0.31% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.08 GiB | 0.40% |
| **Total** node=isim-dev2 | 11.16 GiB | 58.30% |

Idle system CPU is low: 0.60 cores in total (5.48% of allocatable). `kube-system` (0.25 cores) and `cattle-monitoring-system` (0.23 cores) account for most of it. Memory is the constraint: system containers hold 11.16 GiB working set (58.30% of allocatable). The largest are `kube-system` (3.60 GiB), `harvester-system` (3.05 GiB, which includes KubeVirt and CDI), `cattle-monitoring-system` (1.82 GiB) and `cattle-system` (1.23 GiB). Working set includes active page cache, so part of it is reclaimable.

### per-namespace resource requests

Result: PASS | Duration: 0s

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="cpu", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=kube-system, node=isim-dev2 | 2.58 cores | 23.39% |
| namespace=harvester-system, node=isim-dev2 | 0.99 cores | 9.04% |
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.15 cores | 10.45% |
| namespace=longhorn-system, node=isim-dev2 | 1.32 cores | 12.00% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.01 cores | 0.09% |
| **Total** node=isim-dev2 | 6.05 cores | 54.96% |

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="memory", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=kube-system, node=isim-dev2 | 2.77 GiB | 14.48% |
| namespace=harvester-system, node=isim-dev2 | 2.87 GiB | 14.98% |
| namespace=cattle-monitoring-system, node=isim-dev2 | 2.04 GiB | 10.66% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.12 GiB | 0.65% |
| **Total** node=isim-dev2 | 7.80 GiB | 40.77% |

Requests are what the scheduler locks away from VMs. System pods request 6.05 cores (54.96%) and 7.80 GiB (40.77%), which leaves about 4.96 cores and 11.34 GiB that VMs can request. The CPU requests are about 10 times the CPU actually used (0.60 cores), so CPU requests, not CPU use, limit how many VMs can be scheduled. `longhorn-system`, `cattle-system` and the fleet and CAPI namespaces have no memory request rows; that memory is used but not reserved.

### host memory

Result: PASS | Duration: 0s

Query: `node_memory_MemTotal_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable |
|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 19.14 GiB | 100.00% |

Query: `node_memory_MemAvailable_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable |
|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 7.18 GiB | 37.51% |

The host has 19.14 GiB, of which 7.18 GiB is available (37.51%). Treat 7.18 GiB as the memory actually left for VMs, which is less than the 11.34 GiB that requests leave free. Do not subtract the system working set from memory in use: the two are not comparable.

### node allocatable resources

Result: PASS | Duration: 0s

Query: `kube_node_status_allocatable{resource="cpu"}`

| Labels | Value |
|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.11:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=cpu, service=rancher-monitoring-kube-state-metrics, unit=core | 11.01 cores |

Query: `kube_node_status_allocatable{resource="memory"}`

| Labels | Value |
|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.11:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=memory, service=rancher-monitoring-kube-state-metrics, unit=byte | 19.14 GiB |

Allocatable is 11.01 cores and 19.14 GiB. Memory allocatable equals the host's total memory, so no memory is reserved for the host OS, kubelet or containerd (see the next section).

## node-capacity

### node os info

Result: PASS | Duration: 0s

**node/isim-dev2**

| Attribute | Value |
|---|---|
| architecture | amd64 |
| container.runtime | containerd://2.3.7-k3s1 |
| cpu.allocatable | 11010m |
| cpu.capacity | 12 |
| ephemeral-storage.allocatable | 226723157019 |
| ephemeral-storage.capacity | 233062456Ki |
| kernel.version | 6.12.0-160000.40-default |
| kubelet.version | v1.36.6+rke2r1 |
| memory.allocatable | 20067348Ki |
| memory.capacity | 20067348Ki |
| os.image | Harvester v1.9.1 |
| pods.capacity | 200 |
| pods.running | 76 |

- **CPU:** capacity 12, allocatable 11.01 cores, so 0.99 cores is reserved.
- **Memory:** allocatable equals capacity (20067348Ki). No memory is reserved: `kube-reserved`, `system-reserved` and the hard eviction threshold for memory are all unset. As a result:
  - The scheduler can commit all memory to pods and VMs, even though the host OS, kubelet and containerd already use part of it.
  - Under memory pressure, the kernel OOM killer may act before the kubelet evicts anything. It may kill a system pod or a VM's `virt-launcher`.
  - Check `kubelet-arg` (`kube-reserved`, `system-reserved`, `eviction-hard`) in the RKE2 config. It cannot be read from the API.
- **Pods:** 76 of 200 are running.
- **OS:** Harvester v1.9.1, kernel 6.12.0, kubelet v1.36.6+rke2r1.

### node disk info

Result: PASS | Duration: 30s

Command on isim-dev2: `nsenter --target 1 --mount -- lsblk -o NAME,KNAME,SIZE,FSTYPE,LABEL,MOUNTPOINTS,TYPE,PKNAME,ROTA,MODEL -J`

<details><summary>stdout</summary>

```json
{
  "blockdevices": [
    {
      "name": "loop0",
      "kname": "loop0",
      "size": "3G",
      "fstype": "ext2",
      "label": "COS_ACTIVE",
      "mountpoints": [
        "/"
      ],
      "type": "loop",
      "pkname": null,
      "rota": true,
      "model": null
    },
    {
      "name": "sda",
      "kname": "sda",
      "size": "50G",
      "fstype": "ext4",
      "label": null,
      "mountpoints": [
        "/var/lib/kubelet/pods/79238785-e24c-4c23-b940-d40074e9c58a/volume-subpaths/pvc-c463ef49-03cf-4f59-9097-558277f498b0/prometheus/2",
        "/var/lib/kubelet/pods/79238785-e24c-4c23-b940-d40074e9c58a/volumes/kubernetes.io~csi/pvc-c463ef49-03cf-4f59-9097-558277f498b0/mount",
        "/var/lib/kubelet/plugins/kubernetes.io/csi/driver.longhorn.io/9d2d723b1219f78e75185407a95b814246606c8643f8a01259fed70f694c5774/globalmount"
      ],
      "type": "disk",
      "pkname": null,
      "rota": true,
      "model": "VIRTUAL-DISK"
    },
    {
      "name": "sdb",
      "kname": "sdb",
      "size": "5G",
      "fstype": "ext4",
      "label": null,
      "mountpoints": [
        "/var/lib/kubelet/pods/82e825fc-8a56-414f-9c92-c7751060ecd3/volume-subpaths/pvc-aad8e794-2426-43a6-aa93-6c7128671750/alertmanager/3",
        "/var/lib/kubelet/pods/82e825fc-8a56-414f-9c92-c7751060ecd3/volumes/kubernetes.io~csi/pvc-aad8e794-2426-43a6-aa93-6c7128671750/mount",
        "/var/lib/kubelet/plugins/kubernetes.io/csi/driver.longhorn.io/49c15dea756c49bdb65d29e243a904f536fb8ae28ab54051b114f16c92a4bc40/globalmount"
      ],
      "type": "disk",
      "pkname": null,
      "rota": true,
      "model": "VIRTUAL-DISK"
    },
    {
      "name": "sdc",
      "kname": "sdc",
      "size": "2G",
      "fstype": "ext4",
      "label": null,
      "mountpoints": [
        "/var/lib/kubelet/pods/9c6c3624-78de-4db9-bc94-e3d004b6ab07/volumes/kubernetes.io~csi/pvc-3886aa23-039d-48f8-9cda-d3d1fa759ed6/mount",
        "/var/lib/kubelet/plugins/kubernetes.io/csi/driver.longhorn.io/dfdc9d3958f4e3174580c46906a4c7deb7f02e5eb30af0d1de5c9af565aeaed0/globalmount"
      ],
      "type": "disk",
      "pkname": null,
      "rota": true,
      "model": "VIRTUAL-DISK"
    },
    {
      "name": "sr0",
      "kname": "sr0",
      "size": "2K",
      "fstype": null,
      "label": null,
      "mountpoints": [],
      "type": "rom",
      "pkname": null,
      "rota": false,
      "model": "QEMU DVD-ROM"
    },
    {
      "name": "vda",
      "kname": "vda",
      "size": "250G",
      "fstype": null,
      "label": null,
      "mountpoints": [],
      "type": "disk",
      "pkname": null,
      "rota": true,
      "model": null,
      "children": [
        {
          "name": "vda1",
          "kname": "vda1",
          "size": "64M",
          "fstype": "vfat",
          "label": "COS_GRUB",
          "mountpoints": [],
          "type": "part",
          "pkname": "vda",
          "rota": true,
          "model": null
        },
        {
          "name": "vda2",
          "kname": "vda2",
          "size": "50M",
          "fstype": "ext4",
          "label": "COS_OEM",
          "mountpoints": [
            "/oem"
          ],
          "type": "part",
          "pkname": "vda",
          "rota": true,
          "model": null
        },
        {
          "name": "vda3",
          "kname": "vda3",
          "size": "8G",
          "fstype": "ext4",
          "label": "COS_RECOVERY",
          "mountpoints": [],
          "type": "part",
          "pkname": "vda",
          "rota": true,
          "model": null
        },
        {
          "name": "vda4",
          "kname": "vda4",
          "size": "15G",
          "fstype": "ext4",
          "label": "COS_STATE",
          "mountpoints": [
            "/run/initramfs/cos-state"
          ],
          "type": "part",
          "pkname": "vda",
          "rota": true,
          "model": null
        },
        {
          "name": "vda5",
          "kname": "vda5",
          "size": "226.9G",
          "fstype": "ext4",
          "label": "COS_PERSISTENT",
          "mountpoints": [
            "/var/lib/kubelet/pods/9c6c3624-78de-4db9-bc94-e3d004b6ab07/volume-subpaths/sc-dashboard-provider/grafana/3",
            "/var/lib/kubelet/pods/9c6c3624-78de-4db9-bc94-e3d004b6ab07/volume-subpaths/config/grafana/0",
            "/var/lib/kubelet/pods/d2e01499-3e63-4c45-b6b3-294092ae04ac/volume-subpaths/multus-cfg/kube-rke2-multus/2",
            "/var/lib/longhorn",
            "/var/crash",
            "/var/lib/third-party",
            "/var/lib/cni",
            "/var/lib/NetworkManager",
            "/var/lib/wicked",
            "/var/lib/kubelet",
            "/var/lib/rancher",
            "/var/log",
            "/usr/libexec",
            "/root",
            "/opt",
            "/home",
            "/etc/pki/trust/anchors",
            "/etc/cni",
            "/etc/nvme",
            "/etc/iscsi",
            "/etc/ssh",
            "/etc/rancher",
            "/etc/systemd",
            "/etc/NetworkManager",
            "/usr/local"
          ],
          "type": "part",
          "pkname": "vda",
          "rota": true,
          "model": null
        }
      ]
    },
    {
      "name": "vdb",
      "kname": "vdb",
      "size": "100G",
      "fstype": "ext4",
      "label": "HARV_LH_DEFAULT",
      "mountpoints": [
        "/var/lib/harvester/defaultdisk"
      ],
      "type": "disk",
      "pkname": null,
      "rota": true,
      "model": null
    }
  ]
}
```

</details>

| Device | Size | Role |
|---|---|---|
| `vda` (virtio-blk) | 250G | OS disk: `COS_GRUB`, `COS_OEM`, `COS_RECOVERY`, `COS_STATE` (15G), `COS_PERSISTENT` (226.9G, holds `/var/lib/rancher`, `/var/lib/kubelet`, `/var/lib/longhorn` and `/var/log`) |
| `vdb` (virtio-blk) | 100G | `HARV_LH_DEFAULT`, the default Longhorn disk at `/var/lib/harvester/defaultdisk` |
| `sda`, `sdb`, `sdc` | 50G, 5G, 2G | Attached Longhorn volumes (CSI mounts) for Prometheus, Alertmanager and Grafana. These are not node disks. |
| `loop0` | 3G | `COS_ACTIVE`, the root filesystem |

All disks are virtual, with no model reported for the virtio-blk `vdX` disks. `rota: true` describes the virtual device, not the host disk under it, so the SSD/HDD type is not known. Longhorn recommends SSD or NVMe. etcd and the Longhorn data share the same kind of virtual storage, so expect storage and etcd latency to depend on the host's disk and cache mode.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run.
