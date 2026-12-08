# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-08T23:33:55Z | 20261208163123 |

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [etcd-benchmark](#etcd-benchmark)
  - [etcd healthcheck](#etcd-healthcheck)
  - [etcd benchmark (serial)](#etcd-benchmark-serial)
  - [etcd benchmark (concurrent)](#etcd-benchmark-concurrent)
  - [etcd check perf](#etcd-check-perf)
  - [etcd monitoring (promql)](#etcd-monitoring-promql)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

All 5 cases passed. The single etcd member (v3.6.14) is healthy. Under load, WAL fsync p99 was 3.23 ms (guidance < 10 ms) and backend commit p99 was 7.92 ms (guidance < 25 ms), so etcd disk latency is within etcd's own guidance. `etcdctl check perf` passed at 150 writes/s. The node is a VM, so these fsync figures depend on the hypervisor's disk cache mode, and with one member there is no fault tolerance.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| etcd-benchmark | PASS | 5 | 0 | 0 | 5 |

## Failures

No errors.

## etcd-benchmark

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
EtcdBenchmarkLocalPath=/home/isim/.hvperf/tools/benchmark
EtcdBenchmarkOutputFormat=--report-perfdash
EtcdctlLocalPath=/home/isim/.hvperf/tools/etcdctl
EtcdctlOutputFormat=json
EtcdEndpoints=https://127.0.0.1:2379
EtcdMetricsPath=/metrics
EtcdMetricsPortName=metrics
EtcdMetricsScheme=http
EtcdRemoteCopyTargetDir=/usr/local/bin/
EtcdRemoteTLSCertDir=/host/rancher/rke2/server/tls/etcd
CheckPerfLoadSize=s
PutLoadSize=10000
PutKeySize=8
PutValSize=256
GRPCConnCount=1
GRPCClientCount=1
```

</details>

### etcd healthcheck

Result: PASS | Duration: 0s

Command on isim-dev2: `etcdctl endpoint status -w json --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key`

<details><summary>stdout</summary>

```json
[
  {
    "Endpoint": "https://127.0.0.1:2379",
    "Status": {
      "header": {
        "cluster_id": 16223287321001910940,
        "member_id": 13598352875543203724,
        "revision": 7814284,
        "raft_term": 20
      },
      "version": "3.6.14",
      "dbSize": 50679808,
      "leader": 13598352875543203724,
      "raftIndex": 8010337,
      "raftTerm": 20,
      "raftAppliedIndex": 8010337,
      "dbSizeInUse": 33890304,
      "storageVersion": "3.6.0",
      "dbSizeQuota": 2147483648,
      "downgradeInfo": {}
    }
  }
]
```

</details>

Command on isim-dev2: `etcdctl endpoint health -w json --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key`

<details><summary>stdout</summary>

```json
[
  {
    "endpoint": "https://127.0.0.1:2379",
    "health": true,
    "took": "6.96033ms"
  }
]
```

</details>

Command on isim-dev2: `etcdctl member list -w json --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key`

<details><summary>stdout</summary>

```json
{
  "header": {
    "cluster_id": 16223287321001910940,
    "member_id": 13598352875543203724,
    "raft_term": 20
  },
  "members": [
    {
      "ID": 13598352875543203724,
      "name": "isim-dev2-5adc4934",
      "peerURLs": [
        "https://192.168.122.30:2380"
      ],
      "clientURLs": [
        "https://192.168.122.30:2379"
      ]
    }
  ]
}
```

</details>

| Check | Value |
|---|---|
| Members | 1 (`isim-dev2-5adc4934`), leader is itself |
| Version | 3.6.14 (storage 3.6.0) |
| Health | `true`, took 6.96 ms |
| Raft term / index | 20 / 8010337 (applied index equal) |
| DB size / in use | 48.33 MiB / 32.32 MiB (in use / total = 0.67) |
| Quota | 2 GiB; DB is 2.36% of it |

- **Fragmentation:** in use / total is 0.67, above the 0.5 alert ratio, and the in-use data is below 100 MiB. No alert.
- **Quota:** far below the 95% `etcdDatabaseQuotaLowSpace` threshold.
- **One member:** the cluster has no quorum redundancy. If this member or its disk is lost, the control plane is lost.

### etcd benchmark (serial)

Result: PASS | Duration: 13s

**etcd benchmark summary**

| Test | p50 | p90 | p99 |
|---|---|---|---|
| put, 1 client | 0.81 ms | 1.40 ms | 2.56 ms |
| range (linearizable), 1 client | 0.16 ms | 0.25 ms | 0.74 ms |
| range (serializable), 1 client | 0.13 ms | 0.19 ms | 0.51 ms |

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 1 --clients 1 put --key-size 8 --sequential-keys --total 10000 --val-size 256 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 0.8053,
        "Perc90": 1.4017,
        "Perc99": 2.5555
      },
      "labels": {
        "Operation": "PUT"
      },
      "unit": "ms"
    }
  ]
}
```

</details>

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 1 --clients 1 range hvperf-probe --consistency l --total 10000 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 0.1634,
        "Perc90": 0.2504,
        "Perc99": 0.7439
      },
      "labels": {
        "Operation": "RANGE"
      },
      "unit": "ms"
    }
  ]
}
```

</details>

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 1 --clients 1 range hvperf-probe --consistency s --total 10000 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 0.1297,
        "Perc90": 0.1947,
        "Perc99": 0.5078
      },
      "labels": {
        "Operation": "RANGE"
      },
      "unit": "ms"
    }
  ]
}
```

</details>

The serial case runs 10,000 operations with 1 client, 8-byte keys and 256-byte values.

| Operation | p50 | p99 |
|---|---|---|
| put | 0.81 ms | 2.56 ms |
| range, linearizable | 0.16 ms | 0.74 ms |
| range, serializable | 0.13 ms | 0.51 ms |

No source gives a threshold for benchmark latencies, so these are reported for comparison only. Puts take about 5 times as long as reads because every put waits for a WAL fsync.

### etcd benchmark (concurrent)

Result: PASS | Duration: 3s

**etcd benchmark summary**

| Test | p50 | p90 | p99 |
|---|---|---|---|
| put, 500 clients | 10.45 ms | 20.03 ms | 36.88 ms |
| range (linearizable), 500 clients | 3.93 ms | 12.24 ms | 30.20 ms |
| range (serializable), 500 clients | 3.06 ms | 11.25 ms | 35.65 ms |

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 100 --clients 500 put --key-size 8 --sequential-keys --total 50000 --val-size 256 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 10.4532,
        "Perc90": 20.0274,
        "Perc99": 36.8802
      },
      "labels": {
        "Operation": "PUT"
      },
      "unit": "ms"
    }
  ]
}
```

</details>

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 100 --clients 500 range hvperf-probe --consistency l --total 50000 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 3.9262,
        "Perc90": 12.238,
        "Perc99": 30.2034
      },
      "labels": {
        "Operation": "RANGE"
      },
      "unit": "ms"
    }
  ]
}
```

</details>

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 100 --clients 500 range hvperf-probe --consistency s --total 50000 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 3.0558,
        "Perc90": 11.2502,
        "Perc99": 35.6472
      },
      "labels": {
        "Operation": "RANGE"
      },
      "unit": "ms"
    }
  ]
}
```

</details>

The concurrent case runs 50,000 operations with 500 clients over 100 connections; these hvperf settings are fixed.

| Operation | p50 | p99 |
|---|---|---|
| put | 10.45 ms | 36.88 ms |
| range, linearizable | 3.93 ms | 30.20 ms |
| range, serializable | 3.06 ms | 35.65 ms |

There is no threshold for these figures. They are a baseline to compare future runs against.

### etcd check perf

Result: PASS | Duration: 1m00s

Command on isim-dev2: `etcdctl check perf --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key -w json --load s`

<details><summary>stdout</summary>

```
PASS: Throughput is 150 writes/s
PASS: Slowest request took 0.042713s
PASS: Stddev is 0.001262s
PASS
```

</details>

`etcdctl check perf --load s` reports:

```text
PASS: Throughput is 150 writes/s
PASS: Slowest request took 0.042713s
PASS: Stddev is 0.001262s
PASS
```

### etcd monitoring (promql)

Result: PASS | Duration: 0s

Query: `histogram_quantile(0.99,sum by (le, pod) (rate(etcd_disk_wal_fsync_duration_seconds_bucket{namespace='kube-system'}[1m27s])))`

| Labels | Value |
|---|---|
| pod=etcd-isim-dev2 | 0.0032295054945054944 |

Query: `histogram_quantile(0.99,sum by (le, pod) (rate(etcd_disk_backend_commit_duration_seconds_bucket{namespace='kube-system'}[1m27s])))`

| Labels | Value |
|---|---|
| pod=etcd-isim-dev2 | 0.007915555555555558 |

Query: `sum by (pod) (rate(etcd_disk_wal_write_bytes_total{namespace='kube-system'}[1m27s]))`

| Labels | Value |
|---|---|
| pod=etcd-isim-dev2 | 461498.7428571428 |

Query: `histogram_quantile(0.99,sum by (le, pod, To) (rate(etcd_network_peer_round_trip_time_seconds_bucket{namespace='kube-system', ConnectionType='ROUND_TRIPPER_RAFT_MESSAGE'}[1m27s])))`

_No samples returned._

Query: `sum by (pod, To) (rate(etcd_network_peer_sent_failures_total{namespace="kube-system"}[1m27s]))`

_No samples returned._

Query: `sum by (pod, From) (rate(etcd_network_peer_received_failures_total{namespace="kube-system"}[1m27s]))`

_No samples returned._

| Metric | Value | Guidance |
|---|---|---|
| WAL fsync p99 | 3.23 ms | healthy < 10 ms (etcd FAQ) |
| Backend commit p99 | 7.92 ms | healthy < 25 ms (etcd FAQ) |
| WAL write rate | 0.44 MiB/s | no threshold |
| Peer RTT and failures | no samples | one member has no peers; this is not a fault |

The window (`[1m27s]`) is sized to the benchmark load, so these figures describe the cluster under load, not at idle. Both disk latencies are well inside the guidance. etcd sits on `COS_PERSISTENT` (`vda`), a virtio-blk disk on the hypervisor, so fsync latency depends on the host's disk cache mode. If the host acknowledges fsync from a write-back cache, the low figure would not hold after a host crash. The kbench results show the same pattern (writes faster than reads). Check the cache mode on the hypervisor.

## Cluster health after the run

All healthy. After the run, every pod in the system namespaces was Running or Completed and fully Ready. No system pod restarted or was replaced during the run.
