# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T21:55:54Z | 20261203145506 |

Compared with the previous run: `hvperf-kvm-1.9.1-20261203T211701Z` (Run ID 20261203141701).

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

All 6 cases passed again, and the footprint is the same as in the previous run: system pods request 6.05 cores (54.96%) and 7.80 GiB (40.77%), unchanged. Idle use is 0.64 cores and 10.43 GiB working set, and `MemAvailable` is 8.14 GiB. The cluster is still fit only for a small lab VM workload, and memory allocatable still equals capacity, so no memory is reserved for the host. Compared with `hvperf-kvm-1.9.1-20261203T211701Z`, 38 minutes earlier. Harvester is v1.9.1 in both runs, but the `hvperf` binary changed: from `1.9+38d82d9` to `0.0.1+b0d470d` (rebuilt at 21:49Z, between the runs). Suite parameters and query text are the same, and the node is unchanged.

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

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| namespace=cattle-monitoring-system, node=isim-dev2 | 0.261 cores | 2.37% | 0.227 cores | +0.034 cores |
| namespace=harvester-system, node=isim-dev2 | 0.053 cores | 0.48% | 0.050 cores | +0.002 cores |
| namespace=kube-system, node=isim-dev2 | 0.256 cores | 2.32% | 0.251 cores | +0.005 cores |
| namespace=longhorn-system, node=isim-dev2 | 0.041 cores | 0.37% | 0.042 cores | -0.001 cores |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.001 cores | 0.01% | 0.001 cores | 0.000 cores |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.004 cores | 0.04% | 0.004 cores | 0.000 cores |
| namespace=cattle-system, node=isim-dev2 | 0.018 cores | 0.17% | 0.022 cores | -0.004 cores |
| namespace=cattle-capi-system, node=isim-dev2 | 0.003 cores | 0.03% | 0.003 cores | 0.000 cores |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.002 cores | 0.02% | 0.002 cores | 0.000 cores |
| **Total** node=isim-dev2 | 0.639 cores | 5.80% | 0.603 cores | +0.036 cores |

Query: `avg_over_time((sum by (namespace, node) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[5m:30s])`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.77 GiB | 9.23% | 1.82 GiB | -0.054 GiB |
| namespace=harvester-system, node=isim-dev2 | 2.86 GiB | 14.95% | 3.05 GiB | -0.186 GiB |
| namespace=kube-system, node=isim-dev2 | 3.57 GiB | 18.65% | 3.60 GiB | -0.030 GiB |
| namespace=longhorn-system, node=isim-dev2 | 0.84 GiB | 4.41% | 0.84 GiB | +0.005 GiB |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.11 GiB | 0.57% | 0.20 GiB | -0.092 GiB |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.29 GiB | 1.52% | 0.28 GiB | +0.011 GiB |
| namespace=cattle-system, node=isim-dev2 | 0.84 GiB | 4.39% | 1.23 GiB | -0.394 GiB |
| namespace=cattle-capi-system, node=isim-dev2 | 0.06 GiB | 0.32% | 0.06 GiB | +0.002 GiB |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.08 GiB | 0.44% | 0.08 GiB | +0.008 GiB |
| **Total** node=isim-dev2 | 10.43 GiB | 54.49% | 11.16 GiB | -0.730 GiB |

Idle CPU is 0.64 cores (5.80% of allocatable), 0.036 cores more than in the previous run, mostly in `cattle-monitoring-system` (+0.034 cores). Memory working set is 10.43 GiB (54.49%), 0.73 GiB less than before, mostly in `cattle-system` (-0.394 GiB) and `harvester-system` (-0.186 GiB). The scope and queries are the same, so these are like-for-like differences. They are small and look like normal variation between two idle samples 38 minutes apart (both runs came right after other benchmarks). Two runs show a difference, not a trend.

### per-namespace resource requests

Result: PASS | Duration: 0s

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="cpu", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| namespace=kube-system, node=isim-dev2 | 2.58 cores | 23.39% | 2.58 cores | 0.00 cores |
| namespace=harvester-system, node=isim-dev2 | 0.99 cores | 9.04% | 0.99 cores | 0.00 cores |
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.15 cores | 10.45% | 1.15 cores | 0.00 cores |
| namespace=longhorn-system, node=isim-dev2 | 1.32 cores | 12.00% | 1.32 cores | 0.00 cores |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.01 cores | 0.09% | 0.01 cores | 0.00 cores |
| **Total** node=isim-dev2 | 6.05 cores | 54.96% | 6.05 cores | 0.00 cores |

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="memory", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| namespace=kube-system, node=isim-dev2 | 2.77 GiB | 14.48% | 2.77 GiB | 0.00 GiB |
| namespace=harvester-system, node=isim-dev2 | 2.87 GiB | 14.98% | 2.87 GiB | 0.00 GiB |
| namespace=cattle-monitoring-system, node=isim-dev2 | 2.04 GiB | 10.66% | 2.04 GiB | 0.00 GiB |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.12 GiB | 0.65% | 0.12 GiB | 0.00 GiB |
| **Total** node=isim-dev2 | 7.80 GiB | 40.77% | 7.80 GiB | 0.00 GiB |

Requests are unchanged: 6.05 cores (54.96%) and 7.80 GiB (40.77%). About 4.96 cores and 11.34 GiB remain for VMs to request. CPU requests are still about 9.5 times the CPU actually used, so CPU requests, not CPU use, limit how many VMs can be scheduled.

### host memory

Result: PASS | Duration: 0s

Query: `node_memory_MemTotal_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 19.14 GiB | 100.00% | 19.14 GiB | 0.00 GiB |

Query: `node_memory_MemAvailable_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 8.14 GiB | 42.53% | 7.18 GiB | +0.96 GiB |

Host memory is 19.14 GiB, unchanged. `MemAvailable` is 8.14 GiB (42.53%), 0.96 GiB more than in the previous run, which matches the lower system working set. Treat 8.14 GiB as the memory actually left for VMs.

### node allocatable resources

Result: PASS | Duration: 0s

Query: `kube_node_status_allocatable{resource="cpu"}`

| Labels | Value | Previous | Change |
|---|---|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.11:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=cpu, service=rancher-monitoring-kube-state-metrics, unit=core | 11.01 cores | 11.01 cores | 0.00 cores |

Query: `kube_node_status_allocatable{resource="memory"}`

| Labels | Value | Previous | Change |
|---|---|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.11:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=memory, service=rancher-monitoring-kube-state-metrics, unit=byte | 19.14 GiB | 19.14 GiB | 0.00 GiB |

Allocatable is unchanged at 11.01 cores and 19.14 GiB. Memory allocatable still equals the host's total memory, so no memory is reserved for the host OS, kubelet or containerd.

## node-capacity

### node os info

Result: PASS | Duration: 0s

**node/isim-dev2**

| Attribute | Value | Previous |
|---|---|---|
| architecture | amd64 | amd64 |
| container.runtime | containerd://2.3.7-k3s1 | containerd://2.3.7-k3s1 |
| cpu.allocatable | 11010m | 11010m |
| cpu.capacity | 12 | 12 |
| ephemeral-storage.allocatable | 226723157019 | 226723157019 |
| ephemeral-storage.capacity | 233062456Ki | 233062456Ki |
| kernel.version | 6.12.0-160000.40-default | 6.12.0-160000.40-default |
| kubelet.version | v1.36.6+rke2r1 | v1.36.6+rke2r1 |
| memory.allocatable | 20067348Ki | 20067348Ki |
| memory.capacity | 20067348Ki | 20067348Ki |
| os.image | Harvester v1.9.1 | Harvester v1.9.1 |
| pods.capacity | 200 | 200 |
| pods.running | 76 | 76 |

Nothing changed from the previous run.

- **CPU:** capacity 12, allocatable 11.01 cores, so 0.99 cores is reserved.
- **Memory:** allocatable equals capacity (20067348Ki). No memory is reserved: `kube-reserved`, `system-reserved` and the hard eviction threshold for memory are all unset. The scheduler can commit all memory to pods and VMs, and under memory pressure the kernel OOM killer may act before the kubelet evicts anything. Check `kubelet-arg` (`kube-reserved`, `system-reserved`, `eviction-hard`) in the RKE2 config.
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

The `lsblk` output is identical to the previous run.

| Device | Size | Role |
|---|---|---|
| `vda` (virtio-blk) | 250G | OS disk: `COS_GRUB`, `COS_OEM`, `COS_RECOVERY`, `COS_STATE` (15G), `COS_PERSISTENT` (226.9G, holds `/var/lib/rancher`, `/var/lib/kubelet`, `/var/lib/longhorn` and `/var/log`) |
| `vdb` (virtio-blk) | 100G | `HARV_LH_DEFAULT`, the default Longhorn disk at `/var/lib/harvester/defaultdisk` |
| `sda`, `sdb`, `sdc` | 50G, 5G, 2G | Attached Longhorn volumes (CSI mounts) for Prometheus, Alertmanager and Grafana. These are not node disks. |
| `loop0` | 3G | `COS_ACTIVE`, the root filesystem |

All disks are virtual. `rota: true` describes the virtual device, not the host disk under it, so the SSD/HDD type is not known.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run.
