# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-08T23:15:10Z | 20261208161413 |

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [node-capacity](#node-capacity)
  - [node os info](#node-os-info)
  - [node disk info](#node-disk-info)
- [system-footprint](#system-footprint)
  - [per-namespace resource usage](#per-namespace-resource-usage)
  - [per-namespace resource requests](#per-namespace-resource-requests)
  - [host memory](#host-memory)
  - [node allocatable resources](#node-allocatable-resources)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

Both suites passed, so the footprint data is complete. The node is a single virtual machine (12 vCPU, 19.14 GiB). At idle, the Harvester system namespaces use 0.62 cores and 10.66 GiB of working set. They request 6.05 cores (54.96% of allocatable CPU) and 7.80 GiB of memory. After the system overhead, about 4.96 cores are left to schedule and 7.24 GiB of host memory is available. Pick VM sizes with this in mind. The node reserves no memory for the host OS (allocatable equals capacity), which is a risk under memory pressure. See [node os info](#node-os-info).

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| node-capacity | PASS | 2 | 0 | 0 | 2 |
| system-footprint | PASS | 4 | 0 | 0 | 4 |

## Failures

No errors.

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
| memory.allocatable | 20067352Ki |
| memory.capacity | 20067352Ki |
| os.image | Harvester v1.9.1 |
| pods.capacity | 200 |
| pods.running | 79 |

- **No memory reservation.** `memory.allocatable` equals `memory.capacity` (20067352Ki), so `kube-reserved`, `system-reserved` and the memory eviction threshold are all unset. The scheduler can commit all of the node's memory to pods and VMs, even though the host OS, kubelet and containerd already use part of it. Under memory pressure, the kernel OOM killer can act before the kubelet evicts anything. It may kill a system pod or a VM's `virt-launcher` instead of a lower-priority workload. Check `kubelet-arg` (`kube-reserved`, `system-reserved`, `eviction-hard`) in the RKE2 config; these values are not visible through the API.
- **CPU reservation only.** Capacity is 12 and allocatable is 11.01 cores, so only about 0.99 cores are held back for the host.
- 79 of 200 pod slots are in use.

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
      "size": "2G",
      "fstype": "ext4",
      "label": null,
      "mountpoints": [
        "/var/lib/kubelet/pods/b29263a5-4ca6-46e7-9afd-0146fe2c23d3/volumes/kubernetes.io~csi/pvc-3886aa23-039d-48f8-9cda-d3d1fa759ed6/mount",
        "/var/lib/kubelet/plugins/kubernetes.io/csi/driver.longhorn.io/dfdc9d3958f4e3174580c46906a4c7deb7f02e5eb30af0d1de5c9af565aeaed0/globalmount"
      ],
      "type": "disk",
      "pkname": null,
      "rota": true,
      "model": "VIRTUAL-DISK"
    },
    {
      "name": "sdb",
      "kname": "sdb",
      "size": "50G",
      "fstype": "ext4",
      "label": null,
      "mountpoints": [
        "/var/lib/kubelet/pods/abdca9ca-b826-4fda-a941-d92552bb86c2/volume-subpaths/pvc-c463ef49-03cf-4f59-9097-558277f498b0/prometheus/2",
        "/var/lib/kubelet/pods/abdca9ca-b826-4fda-a941-d92552bb86c2/volumes/kubernetes.io~csi/pvc-c463ef49-03cf-4f59-9097-558277f498b0/mount",
        "/var/lib/kubelet/plugins/kubernetes.io/csi/driver.longhorn.io/9d2d723b1219f78e75185407a95b814246606c8643f8a01259fed70f694c5774/globalmount"
      ],
      "type": "disk",
      "pkname": null,
      "rota": true,
      "model": "VIRTUAL-DISK"
    },
    {
      "name": "sdc",
      "kname": "sdc",
      "size": "5G",
      "fstype": "ext4",
      "label": null,
      "mountpoints": [
        "/var/lib/kubelet/pods/c5dd605c-6e47-48ff-80fd-5d0c351bf19f/volume-subpaths/pvc-aad8e794-2426-43a6-aa93-6c7128671750/alertmanager/3",
        "/var/lib/kubelet/pods/c5dd605c-6e47-48ff-80fd-5d0c351bf19f/volumes/kubernetes.io~csi/pvc-aad8e794-2426-43a6-aa93-6c7128671750/mount",
        "/var/lib/kubelet/plugins/kubernetes.io/csi/driver.longhorn.io/49c15dea756c49bdb65d29e243a904f536fb8ae28ab54051b114f16c92a4bc40/globalmount"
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
            "/var/lib/kubelet/pods/b29263a5-4ca6-46e7-9afd-0146fe2c23d3/volume-subpaths/sc-dashboard-provider/grafana/3",
            "/var/lib/kubelet/pods/b29263a5-4ca6-46e7-9afd-0146fe2c23d3/volume-subpaths/config/grafana/0",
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
| `vda` | 250G | OS disk: `COS_GRUB`, `COS_OEM`, `COS_RECOVERY`, `COS_STATE` (15G), `COS_PERSISTENT` (226.9G, holds `/var/lib/rancher`, `/var/lib/kubelet`, `/var/lib/longhorn`, `/var/log`) |
| `vdb` | 100G | `HARV_LH_DEFAULT`, the default Longhorn disk at `/var/lib/harvester/defaultdisk` |
| `loop0` | 3G | `COS_ACTIVE`, the active OS image mounted at `/` |
| `sda`, `sdb`, `sdc` | 2G, 50G, 5G | Attached Longhorn volumes, not node disks: Grafana, Prometheus and Alertmanager PVCs |

All disks are virtual. `vda` and `vdb` are virtio-blk with no model, and the `sdX` devices report `VIRTUAL-DISK`. Their `rota: true` describes the virtual device, not the host disk under it, so the SSD/HDD type is unknown. Longhorn data (`/var/lib/longhorn`) and etcd (under `/var/lib/rancher`) share `COS_PERSISTENT` on `vda`. `vdb` holds the default Longhorn disk.

## system-footprint

### per-namespace resource usage

Result: PASS | Duration: 0s

Query: `sum by (namespace, node) (rate(container_cpu_usage_seconds_total{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}[5m]))`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=cattle-monitoring-system, node=isim-dev2 | 0.213 cores | 1.94% |
| namespace=harvester-system, node=isim-dev2 | 0.055 cores | 0.50% |
| namespace=kube-system, node=isim-dev2 | 0.264 cores | 2.40% |
| namespace=longhorn-system, node=isim-dev2 | 0.042 cores | 0.38% |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.001 cores | 0.01% |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.006 cores | 0.05% |
| namespace=cattle-system, node=isim-dev2 | 0.030 cores | 0.27% |
| namespace=cattle-capi-system, node=isim-dev2 | 0.002 cores | 0.02% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.002 cores | 0.02% |
| **Total** node=isim-dev2 | 0.616 cores | 5.60% |

Query: `avg_over_time((sum by (namespace, node) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[5m:30s])`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.73 GiB | 9.06% |
| namespace=harvester-system, node=isim-dev2 | 2.74 GiB | 14.32% |
| namespace=kube-system, node=isim-dev2 | 3.34 GiB | 17.45% |
| namespace=longhorn-system, node=isim-dev2 | 0.77 GiB | 4.03% |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.20 GiB | 1.05% |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.38 GiB | 2.00% |
| namespace=cattle-system, node=isim-dev2 | 1.34 GiB | 6.99% |
| namespace=cattle-capi-system, node=isim-dev2 | 0.07 GiB | 0.39% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.07 GiB | 0.38% |
| **Total** node=isim-dev2 | 10.66 GiB | 55.69% |

Idle usage is low: 0.62 cores (5.60% of allocatable) in total. `kube-system` (0.26 cores) and `cattle-monitoring-system` (0.21 cores) use the most. Working-set memory is much higher: 10.66 GiB (55.69% of allocatable).

| Namespace | Working set | % of allocatable |
|---|---|---|
| kube-system | 3.34 GiB | 17.45% |
| harvester-system (incl. KubeVirt, CDI) | 2.74 GiB | 14.32% |
| cattle-monitoring-system | 1.73 GiB | 9.06% |
| cattle-system | 1.34 GiB | 6.99% |
| longhorn-system | 0.77 GiB | 4.03% |
| other (fleet, capi, turtles) | 0.72 GiB | 3.82% |

Working set includes active page cache, so this is an upper bound on memory the system pods cannot release. This is the only run, so there is no baseline to call growth against.

### per-namespace resource requests

Result: PASS | Duration: 0s

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="cpu", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=harvester-system, node=isim-dev2 | 0.99 cores | 9.04% |
| namespace=longhorn-system, node=isim-dev2 | 1.32 cores | 12.00% |
| namespace=kube-system, node=isim-dev2 | 2.58 cores | 23.39% |
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.15 cores | 10.45% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.01 cores | 0.09% |
| **Total** node=isim-dev2 | 6.05 cores | 54.96% |

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="memory", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=harvester-system, node=isim-dev2 | 2.87 GiB | 14.98% |
| namespace=kube-system, node=isim-dev2 | 2.77 GiB | 14.48% |
| namespace=cattle-monitoring-system, node=isim-dev2 | 2.04 GiB | 10.66% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.12 GiB | 0.65% |
| **Total** node=isim-dev2 | 7.80 GiB | 40.77% |

The system namespaces request 6.05 cores (54.96%) and 7.80 GiB (40.77%), which leaves about 4.96 cores and 11.34 GiB to schedule for VMs. On this node, CPU requests run out first: they are about 10 times the actual CPU usage (0.62 cores). `kube-system` requests the most CPU (2.58 cores). `longhorn-system` requests 1.32 cores but has no memory-request row, so its pods request no memory. `cattle-system`, the fleet namespaces and `cattle-capi-system` set no requests, so their 1.99 GiB of working set is not counted in the memory requests.

### host memory

Result: PASS | Duration: 0s

Query: `node_memory_MemTotal_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable |
|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 19.14 GiB | 100.00% |

Query: `node_memory_MemAvailable_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable |
|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 7.24 GiB | 37.81% |

MemTotal is 19.14 GiB and MemAvailable is 7.24 GiB (37.81%). That 7.24 GiB is the memory left for VMs on this node right now, which is less than the 11.34 GiB of unrequested memory. Because no memory is reserved, the scheduler may place VMs into memory that the host is already using.

### node allocatable resources

Result: PASS | Duration: 0s

Query: `kube_node_status_allocatable{resource="cpu"}`

| Labels | Value |
|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.21:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=cpu, service=rancher-monitoring-kube-state-metrics, unit=core | 11.01 cores |

Query: `kube_node_status_allocatable{resource="memory"}`

| Labels | Value |
|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.21:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=memory, service=rancher-monitoring-kube-state-metrics, unit=byte | 19.14 GiB |

Allocatable is 11.01 cores and 19.14 GiB. This agrees with `node os info`.

## Cluster health after the run

All healthy. After the run, every pod in the system namespaces was Running or Completed and fully Ready. No system pod restarted or was replaced during the run.
