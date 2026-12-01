# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-01T22:07:44Z | 20261201150647 |

## Summary

Both suites passed with no errors on the single-node cluster `kvm-1.9.1` (Harvester v1.9.1, 12 CPU, 19.14 GiB). System pods use 0.589 cores (5.35% of allocatable) and 11.82 GiB of working-set memory (61.76%). Requests reserve 6.05 cores (54.96%) and 7.80 GiB (40.77%). Memory remains the binding constraint for VMs: 7.34 GiB of host memory is available, and the node reserves no memory (allocatable equals capacity).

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
| namespace=cattle-monitoring-system, node=isim-dev2 | 0.214 cores | 1.94% |
| namespace=harvester-system, node=isim-dev2 | 0.049 cores | 0.45% |
| namespace=kube-system, node=isim-dev2 | 0.258 cores | 2.34% |
| namespace=longhorn-system, node=isim-dev2 | 0.041 cores | 0.37% |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.001 cores | 0.01% |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.004 cores | 0.04% |
| namespace=cattle-system, node=isim-dev2 | 0.017 cores | 0.15% |
| namespace=cattle-capi-system, node=isim-dev2 | 0.002 cores | 0.02% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.002 cores | 0.02% |
| **Total** node=isim-dev2 | 0.589 cores | 5.35% |

Query: `avg_over_time((sum by (namespace, node) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[5m:30s])`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.91 GiB | 9.98% |
| namespace=harvester-system, node=isim-dev2 | 2.99 GiB | 15.64% |
| namespace=kube-system, node=isim-dev2 | 3.77 GiB | 19.72% |
| namespace=longhorn-system, node=isim-dev2 | 0.96 GiB | 5.02% |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.20 GiB | 1.06% |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.30 GiB | 1.57% |
| namespace=cattle-system, node=isim-dev2 | 1.54 GiB | 8.04% |
| namespace=cattle-capi-system, node=isim-dev2 | 0.05 GiB | 0.27% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.09 GiB | 0.47% |
| **Total** node=isim-dev2 | 11.82 GiB | 61.76% |

Compared with the previous run `hvperf-kvm-1.9.1-20261201T210959Z`, 57 minutes earlier. The `hvperf` binary (`1.9+afb067c`), suite parameters (defaults), query text and node configuration are identical, so every difference below is like-for-like.

| Namespace | CPU (cores) | Previous CPU (cores) | Working set (GiB) | Previous working set (GiB) |
|---|---|---|---|---|
| kube-system | 0.258 | 0.255 | 3.77 | 3.77 |
| harvester-system (includes KubeVirt, CDI) | 0.049 | 0.049 | 2.99 | 3.00 |
| cattle-monitoring-system | 0.214 | 0.256 | 1.91 | 1.86 |
| cattle-system | 0.017 | 0.018 | 1.54 | 1.57 |
| longhorn-system | 0.041 | 0.043 | 0.96 | 0.89 |
| cattle-fleet-system, cattle-fleet-local-system | 0.005 | 0.006 | 0.50 | 0.53 |
| cattle-capi-system, cattle-turtles-system | 0.004 | 0.004 | 0.14 | 0.12 |
| **Total** | **0.589 (5.35%)** | **0.630 (5.73%)** | **11.82 (61.76%)** | **11.74 (61.34%)** |

Working set grew 0.08 GiB in total. The largest changes are `longhorn-system` (+0.07 GiB) and `cattle-monitoring-system` (+0.05 GiB), offset by `cattle-system` (-0.04 GiB) and the fleet namespaces (-0.02 GiB). CPU fell 0.041 cores, almost all of it in monitoring. Two runs show a difference, not a trend. Neither change is large enough to change the conclusion. Rancher (`cattle-system`, 1.54 GiB) remains the third-largest memory consumer after kube-system and harvester-system.

### per-namespace resource requests

Result: PASS | Duration: 0s

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="cpu", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=harvester-system, node=isim-dev2 | 0.99 cores | 9.04% |
| namespace=kube-system, node=isim-dev2 | 2.58 cores | 23.39% |
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.15 cores | 10.45% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.01 cores | 0.09% |
| namespace=longhorn-system, node=isim-dev2 | 1.32 cores | 12.00% |
| **Total** node=isim-dev2 | 6.05 cores | 54.96% |

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="memory", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable |
|---|---|---|
| namespace=harvester-system, node=isim-dev2 | 2.87 GiB | 14.98% |
| namespace=kube-system, node=isim-dev2 | 2.77 GiB | 14.48% |
| namespace=cattle-monitoring-system, node=isim-dev2 | 2.04 GiB | 10.66% |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.12 GiB | 0.65% |
| **Total** node=isim-dev2 | 7.80 GiB | 40.77% |

| Namespace | CPU request (cores) | Memory request (GiB) |
|---|---|---|
| kube-system | 2.58 | 2.77 |
| longhorn-system | 1.32 | (no requests) |
| cattle-monitoring-system | 1.15 | 2.04 |
| harvester-system | 0.99 | 2.87 |
| cattle-turtles-system | 0.01 | 0.12 |
| **Total** | **6.05 (54.96%)** | **7.80 (40.77%)** |

Requests are identical to the previous run. `cattle-system`, `cattle-fleet-*`, `cattle-capi-system` and `longhorn-system` set no memory requests. Together they use 3.05 GiB that the scheduler does not see (3.03 GiB in the previous run). Working set is 4.02 GiB above memory requests, so the scheduler underestimates system memory by about a third. CPU is reserved at about 10.3 times actual use.

### host memory

Result: PASS | Duration: 0s

Query: `node_memory_MemTotal_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable |
|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 19.14 GiB | 100.00% |

Query: `node_memory_MemAvailable_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable |
|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 7.34 GiB | 38.35% |

| Metric | Value | Previous run |
|---|---|---|
| MemTotal | 19.14 GiB | 19.14 GiB |
| MemAvailable | 7.34 GiB (38.35%) | 7.22 GiB (37.71%) |

Available memory rose 0.12 GiB, even though system working set grew 0.08 GiB. Page-cache movement can explain that; working set and `MemAvailable` do not track each other directly. About 7.3 GiB is left for VM guest memory.

### node allocatable resources

Result: PASS | Duration: 0s

Query: `kube_node_status_allocatable{resource="cpu"}`

| Labels | Value |
|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.64:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=cpu, service=rancher-monitoring-kube-state-metrics, unit=core | 11.01 cores |

Query: `kube_node_status_allocatable{resource="memory"}`

| Labels | Value |
|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.64:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=memory, service=rancher-monitoring-kube-state-metrics, unit=byte | 19.14 GiB |

| Resource | Capacity | Allocatable | Reserved by node |
|---|---|---|---|
| CPU | 12 | 11.01 | 0.99 cores |
| Memory | 19.14 GiB | 19.14 GiB | **0** |

Unchanged from the previous run. The node reserves CPU but no memory: `kube-reserved`, `system-reserved` and the memory hard eviction threshold are all unset. The scheduler can commit all 19.14 GiB to pods. Under memory pressure, the kernel OOM killer can act before the kubelet evicts anything, and it may kill a system pod or a VM's `virt-launcher`. Check `kubelet-arg` in the RKE2 config for `kube-reserved`, `system-reserved` and `eviction-hard`.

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

Identical to the previous run: single node `isim-dev2`, Harvester v1.9.1, kernel 6.12.0, RKE2 v1.36.6, containerd 2.3.7. It has 12 CPU, 19.14 GiB RAM, and 76 of 200 pods running. It is the only control-plane and etcd member, so the cluster has no high availability. It suits lab use.

### node disk info

Result: PASS | Duration: 30s

Command on isim-dev2: `nsenter --target 1 --mount -- lsblk -o NAME,KNAME,SIZE,FSTYPE,LABEL,MOUNTPOINT,TYPE,PKNAME -J`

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
      "mountpoint": "/",
      "type": "loop",
      "pkname": null
    },
    {
      "name": "sda",
      "kname": "sda",
      "size": "2G",
      "fstype": "ext4",
      "label": null,
      "mountpoint": "/var/lib/kubelet/pods/64930980-4136-486e-895b-71b7f17b35f0/volumes/kubernetes.io~csi/pvc-3886aa23-039d-48f8-9cda-d3d1fa759ed6/mount",
      "type": "disk",
      "pkname": null
    },
    {
      "name": "sdb",
      "kname": "sdb",
      "size": "5G",
      "fstype": "ext4",
      "label": null,
      "mountpoint": "/var/lib/kubelet/pods/5014e088-cd24-4a65-a61e-26d9b30b2206/volumes/kubernetes.io~csi/pvc-aad8e794-2426-43a6-aa93-6c7128671750/mount",
      "type": "disk",
      "pkname": null
    },
    {
      "name": "sdc",
      "kname": "sdc",
      "size": "50G",
      "fstype": "ext4",
      "label": null,
      "mountpoint": "/var/lib/kubelet/pods/8bb7b7e5-133e-4bc4-9a73-0f5d2e5bec0f/volumes/kubernetes.io~csi/pvc-c463ef49-03cf-4f59-9097-558277f498b0/mount",
      "type": "disk",
      "pkname": null
    },
    {
      "name": "sr0",
      "kname": "sr0",
      "size": "2K",
      "fstype": null,
      "label": null,
      "mountpoint": null,
      "type": "rom",
      "pkname": null
    },
    {
      "name": "vda",
      "kname": "vda",
      "size": "250G",
      "fstype": null,
      "label": null,
      "mountpoint": null,
      "type": "disk",
      "pkname": null,
      "children": [
        {
          "name": "vda1",
          "kname": "vda1",
          "size": "64M",
          "fstype": "vfat",
          "label": "COS_GRUB",
          "mountpoint": null,
          "type": "part",
          "pkname": "vda"
        },
        {
          "name": "vda2",
          "kname": "vda2",
          "size": "50M",
          "fstype": "ext4",
          "label": "COS_OEM",
          "mountpoint": "/oem",
          "type": "part",
          "pkname": "vda"
        },
        {
          "name": "vda3",
          "kname": "vda3",
          "size": "8G",
          "fstype": "ext4",
          "label": "COS_RECOVERY",
          "mountpoint": null,
          "type": "part",
          "pkname": "vda"
        },
        {
          "name": "vda4",
          "kname": "vda4",
          "size": "15G",
          "fstype": "ext4",
          "label": "COS_STATE",
          "mountpoint": "/run/initramfs/cos-state",
          "type": "part",
          "pkname": "vda"
        },
        {
          "name": "vda5",
          "kname": "vda5",
          "size": "226.9G",
          "fstype": "ext4",
          "label": "COS_PERSISTENT",
          "mountpoint": "/usr/local",
          "type": "part",
          "pkname": "vda"
        }
      ]
    },
    {
      "name": "vdb",
      "kname": "vdb",
      "size": "100G",
      "fstype": "ext4",
      "label": "HARV_LH_DEFAULT",
      "mountpoint": "/var/lib/harvester/defaultdisk",
      "type": "disk",
      "pkname": null
    }
  ]
}
```

</details>

Identical to the previous run: 250G virtio OS disk (`vda`), 100G Longhorn default disk (`vdb`), and three attached Longhorn volumes (2G, 5G, 50G). The node is a VM, so results reflect nested virtualization. With one node, Longhorn cannot place replicas on separate nodes.

## Cluster health after the run

All system pods are Running and Ready. No pod restarted during the run, and the test namespace `harvester-perf-system` was deleted cleanly.

Restart counts are unchanged from before the run: `longhorn-ui` 33 and 34, `harvester-node-disk-manager` 28, `kube-controller-manager` and `harvester-network-controller` 22. The last restart was about 4h41m ago, consistent with an earlier node reboot.
