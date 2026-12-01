# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-01T22:28:26Z | 20261201152738 |

Compared with the previous run: `hvperf-kvm-1.9.1-20261201T220647Z` (Run ID 20261201150647).

## Summary

Both suites passed with no errors on the single-node cluster `kvm-1.9.1` (Harvester v1.9.1, 12 CPU, 19.14 GiB). System pods use 0.637 cores (5.78% of allocatable) and 11.89 GiB of working-set memory (62.12%). Requests reserve 6.05 cores (54.96%) and 7.80 GiB (40.77%). Memory remains the binding constraint for VMs: 7.44 GiB of host memory is available, and the node reserves no memory (allocatable equals capacity).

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
| namespace=cattle-monitoring-system, node=isim-dev2 | 0.257 cores | 2.33% | 0.214 cores | +0.043 cores |
| namespace=harvester-system, node=isim-dev2 | 0.051 cores | 0.46% | 0.049 cores | +0.002 cores |
| namespace=kube-system, node=isim-dev2 | 0.254 cores | 2.31% | 0.258 cores | -0.004 cores |
| namespace=longhorn-system, node=isim-dev2 | 0.041 cores | 0.37% | 0.041 cores | 0.000 cores |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.001 cores | 0.01% | 0.001 cores | 0.000 cores |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.005 cores | 0.04% | 0.004 cores | 0.000 cores |
| namespace=cattle-system, node=isim-dev2 | 0.024 cores | 0.22% | 0.017 cores | +0.007 cores |
| namespace=cattle-capi-system, node=isim-dev2 | 0.002 cores | 0.02% | 0.002 cores | 0.000 cores |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.002 cores | 0.02% | 0.002 cores | 0.000 cores |
| **Total** node=isim-dev2 | 0.637 cores | 5.78% | 0.589 cores | +0.048 cores |

Query: `avg_over_time((sum by (namespace, node) (container_memory_working_set_bytes{container!="", pod!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"}))[5m:30s])`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.88 GiB | 9.83% | 1.91 GiB | -0.029 GiB |
| namespace=harvester-system, node=isim-dev2 | 2.98 GiB | 15.59% | 2.99 GiB | -0.009 GiB |
| namespace=kube-system, node=isim-dev2 | 3.84 GiB | 20.08% | 3.77 GiB | +0.069 GiB |
| namespace=longhorn-system, node=isim-dev2 | 0.96 GiB | 5.01% | 0.96 GiB | -0.001 GiB |
| namespace=cattle-fleet-local-system, node=isim-dev2 | 0.20 GiB | 1.06% | 0.20 GiB | +0.001 GiB |
| namespace=cattle-fleet-system, node=isim-dev2 | 0.30 GiB | 1.57% | 0.30 GiB | 0.000 GiB |
| namespace=cattle-system, node=isim-dev2 | 1.56 GiB | 8.18% | 1.54 GiB | +0.025 GiB |
| namespace=cattle-capi-system, node=isim-dev2 | 0.06 GiB | 0.33% | 0.05 GiB | +0.013 GiB |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.09 GiB | 0.47% | 0.09 GiB | +0.001 GiB |
| **Total** node=isim-dev2 | 11.89 GiB | 62.12% | 11.82 GiB | +0.069 GiB |

Compared with `hvperf-kvm-1.9.1-20261201T220647Z`, 21 minutes earlier. This run used `hvperf` `1.9+afb067c` on Harvester `v1.9.1`. The N-1 marker predates the version fields, so the versions for N-1 are unknown. Suite parameters (defaults), query text (no query flagged as changed) and node configuration are the same, so the changes below are like-for-like.

| | Value | Previous | Change |
|---|---|---|---|
| CPU, total | 0.637 cores (5.78%) | 0.589 cores | +0.048 cores |
| Working set, total | 11.89 GiB (62.12%) | 11.82 GiB | +0.069 GiB |

CPU rose 0.048 cores, almost all in `cattle-monitoring-system` (+0.043 cores), which reverses the drop between the previous two runs. Working set rose 0.069 GiB, driven by `kube-system` (+0.069 GiB) and `cattle-system` (+0.025 GiB), offset by monitoring (-0.029 GiB). Every per-namespace change is below 0.07 GiB and 0.05 cores. Two runs show a difference, not a trend. The largest consumers are unchanged: kube-system 3.84 GiB, harvester-system (includes KubeVirt, CDI) 2.98 GiB, monitoring 1.88 GiB, and Rancher (`cattle-system`) 1.56 GiB.

### per-namespace resource requests

Result: PASS | Duration: 0s

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="cpu", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| namespace=harvester-system, node=isim-dev2 | 0.99 cores | 9.04% | 0.99 cores | 0.00 cores |
| namespace=kube-system, node=isim-dev2 | 2.58 cores | 23.39% | 2.58 cores | 0.00 cores |
| namespace=cattle-monitoring-system, node=isim-dev2 | 1.15 cores | 10.45% | 1.15 cores | 0.00 cores |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.01 cores | 0.09% | 0.01 cores | 0.00 cores |
| namespace=longhorn-system, node=isim-dev2 | 1.32 cores | 12.00% | 1.32 cores | 0.00 cores |
| **Total** node=isim-dev2 | 6.05 cores | 54.96% | 6.05 cores | 0.00 cores |

Query: `sum by (namespace, node) (kube_pod_container_resource_requests{resource="memory", node!="", namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"})`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| namespace=harvester-system, node=isim-dev2 | 2.87 GiB | 14.98% | 2.87 GiB | 0.00 GiB |
| namespace=kube-system, node=isim-dev2 | 2.77 GiB | 14.48% | 2.77 GiB | 0.00 GiB |
| namespace=cattle-monitoring-system, node=isim-dev2 | 2.04 GiB | 10.66% | 2.04 GiB | 0.00 GiB |
| namespace=cattle-turtles-system, node=isim-dev2 | 0.12 GiB | 0.65% | 0.12 GiB | 0.00 GiB |
| **Total** node=isim-dev2 | 7.80 GiB | 40.77% | 7.80 GiB | 0.00 GiB |

Requests are unchanged: 6.05 cores (54.96%) and 7.80 GiB (40.77%). `cattle-system`, `cattle-fleet-*`, `cattle-capi-system` and `longhorn-system` still set no memory requests. Working set is 4.09 GiB above memory requests, so the scheduler underestimates system memory by about a third. CPU is reserved at about 9.5 times actual use.

### host memory

Result: PASS | Duration: 0s

Query: `node_memory_MemTotal_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 19.14 GiB | 100.00% | 19.14 GiB | 0.00 GiB |

Query: `node_memory_MemAvailable_bytes * on(instance) group_left(nodename) node_uname_info`

| Labels | Value | % of allocatable | Previous | Change |
|---|---|---|---|---|
| container=node-exporter, endpoint=http-metrics, instance=192.168.122.30:9796, job=node-exporter, namespace=cattle-monitoring-system, nodename=isim-dev2, pod=rancher-monitoring-prometheus-node-exporter-8bfxq, service=rancher-monitoring-prometheus-node-exporter | 7.44 GiB | 38.85% | 7.34 GiB | +0.10 GiB |

`MemAvailable` is 7.44 GiB (38.85%), up 0.10 GiB from the previous run; `MemTotal` is unchanged at 19.14 GiB. About 7.4 GiB is left for VM guest memory. Available memory and working set both rose. Page-cache movement can explain that; the two do not track each other directly.

### node allocatable resources

Result: PASS | Duration: 0s

Query: `kube_node_status_allocatable{resource="cpu"}`

| Labels | Value | Previous | Change |
|---|---|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.64:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=cpu, service=rancher-monitoring-kube-state-metrics, unit=core | 11.01 cores | 11.01 cores | 0.00 cores |

Query: `kube_node_status_allocatable{resource="memory"}`

| Labels | Value | Previous | Change |
|---|---|---|---|
| __name__=kube_node_status_allocatable, container=kube-state-metrics, endpoint=http, instance=10.52.0.64:8080, job=kube-state-metrics, namespace=cattle-monitoring-system, node=isim-dev2, pod=rancher-monitoring-kube-state-metrics-55d8c7d85f-qwwgw, resource=memory, service=rancher-monitoring-kube-state-metrics, unit=byte | 19.14 GiB | 19.14 GiB | 0.00 GiB |

| Resource | Capacity | Allocatable | Reserved by node |
|---|---|---|---|
| CPU | 12 | 11.01 | 0.99 cores |
| Memory | 19.14 GiB | 19.14 GiB | **0** |

Unchanged. The node reserves CPU but no memory: `kube-reserved`, `system-reserved` and the memory hard eviction threshold are all unset. Under memory pressure, the kernel OOM killer can act before the kubelet evicts anything, and it may kill a system pod or a VM's `virt-launcher`. Check `kubelet-arg` in the RKE2 config for `kube-reserved`, `system-reserved` and `eviction-hard`.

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

Every attribute matches the previous run: single node `isim-dev2`, Harvester v1.9.1, kernel 6.12.0, RKE2 v1.36.6, containerd 2.3.7. It has 12 CPU, 19.14 GiB RAM, and 76 of 200 pods running. It is the only control-plane and etcd member, so the cluster has no high availability. It suits lab use.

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

Restart counts are unchanged from before the run: `longhorn-ui` 33 and 34, `harvester-node-disk-manager` 28, `kube-controller-manager` and `harvester-network-controller` 22. The last restart was about 5 hours ago, consistent with an earlier node reboot.
