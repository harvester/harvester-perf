# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T21:20:17Z | 20261203141750 |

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

All 5 etcd cases passed. Disk latency is well within etcd's guidance: WAL fsync p99 is 3.90 ms (guidance under 10 ms) and backend commit p99 is 7.43 ms (guidance under 25 ms), measured under benchmark load. etcd is not a bottleneck for this cluster. It has only one member, so there is no etcd redundancy and no peer network to measure.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| etcd-benchmark | PASS | 5 | 0 | 0 | 5 |

## Failures

No errors.

## etcd-benchmark

<details><summary>Parameters</summary>

```
EtcdBenchmarkLocalPath=/home/isim/.hvperf/tools/benchmark
EtcdBenchmarkOutputFormat=--report-perfdash
EtcdctlLocalPath=/home/isim/.hvperf/tools/etcdctl
EtcdctlOutputFormat=json
EtcdEndpoints=https://127.0.0.1:2379
EtcdMetricsPath=/metrics
EtcdMetricsPortName=metrics
EtcdMetricsScheme=http
EtcdNamespace=kube-system
EtcdReadyTimeout=5m0s
EtcdRemoteTLSCertDir=/host/rancher/rke2/server/tls/etcd
EtcdRemoteCopyTargetDir=/usr/local/bin/
DefaultPrimaryContainerName=hvperf
JobActiveDeadline=1h0m0s
JobPodImageName=registry.suse.com/bci/bci-base
JobPodImageTag=15.7
JobPodNode=
JobPodTTLAfterFinished=5m0s
JobPodReadyTimeout=1h0m0s
JobSuspend=false
MonitoringAddonName=rancher-monitoring
MonitoringNamespace=cattle-monitoring-system
MonitoringPodMonitorScrapeInterval=10s
MonitoringWaitPodMonitorTimeout=10m0s
NamespaceReadyTimeout=5m0s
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
        "revision": 4591866,
        "raft_term": 16
      },
      "version": "3.6.14",
      "dbSize": 54960128,
      "leader": 13598352875543203724,
      "raftIndex": 4727096,
      "raftTerm": 16,
      "raftAppliedIndex": 4727096,
      "dbSizeInUse": 33087488,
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
    "took": "4.242877ms"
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
    "raft_term": 16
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
| Members | 1 (`isim-dev2-5adc4934`), which is also the leader |
| Version | 3.6.14 |
| Health | `true`, took 4.24 ms |
| `dbSize` / `dbSizeInUse` | 52.41 MiB / 31.55 MiB (60.20% in use) |
| Quota | 2 GiB; the DB file uses 2.56% of it |

The fragmentation alert fires only when the in-use ratio is below 0.5 and live data is over 100 MiB. Here the ratio is 0.60 and live data is 31.55 MiB, so fragmentation is not a concern. Each benchmark run adds 60,000 puts, so repeated runs grow `dbSize`.

### etcd benchmark (serial)

Result: PASS | Duration: 15s

**etcd benchmark summary**

| Test | p50 | p90 | p99 |
|---|---|---|---|
| put, 1 client | 0.86 ms | 2.33 ms | 4.94 ms |
| range (linearizable), 1 client | 0.13 ms | 0.18 ms | 0.37 ms |
| range (serializable), 1 client | 0.11 ms | 0.16 ms | 0.43 ms |

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 1 --clients 1 put --key-size 8 --sequential-keys --total 10000 --val-size 256 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 0.8584,
        "Perc90": 2.3295,
        "Perc99": 4.942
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
        "Perc50": 0.1266,
        "Perc90": 0.1756,
        "Perc99": 0.367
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
        "Perc50": 0.1089,
        "Perc90": 0.1602,
        "Perc99": 0.43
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

With 1 client, a put takes 0.86 ms at p50 and 4.94 ms at p99. Reads take under 0.5 ms at p99 for both linearizable and serializable ranges. No source gives a threshold for these latencies; use them as the baseline for later runs.

### etcd benchmark (concurrent)

Result: PASS | Duration: 2s

**etcd benchmark summary**

| Test | p50 | p90 | p99 |
|---|---|---|---|
| put, 500 clients | 8.40 ms | 15.34 ms | 29.41 ms |
| range (linearizable), 500 clients | 3.94 ms | 11.15 ms | 29.07 ms |
| range (serializable), 500 clients | 2.20 ms | 6.88 ms | 19.90 ms |

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 100 --clients 500 put --key-size 8 --sequential-keys --total 50000 --val-size 256 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 8.3981,
        "Perc90": 15.3427,
        "Perc99": 29.407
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
        "Perc50": 3.9423,
        "Perc90": 11.1512,
        "Perc99": 29.0744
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
        "Perc50": 2.1967,
        "Perc90": 6.8842,
        "Perc99": 19.903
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

With 500 clients over 100 connections, put p99 rises to 29.41 ms and linearizable range p99 rises to 29.07 ms. Serializable reads are fastest (p99 19.90 ms) because they skip the Raft read-index round. No source gives a threshold; use them as the baseline for later runs.

### etcd check perf

Result: PASS | Duration: 1m00s

Command on isim-dev2: `etcdctl check perf --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key -w json --load s`

<details><summary>stdout</summary>

```
PASS: Throughput is 150 writes/s
PASS: Slowest request took 0.028119s
PASS: Stddev is 0.000950s
PASS
```

</details>

`etcdctl check perf` (load `s`) reports PASS on all three checks: throughput 150 writes/s, slowest request 0.028 s, stddev 0.00095 s.

### etcd monitoring (promql)

Result: PASS | Duration: 0s

Query: `histogram_quantile(0.99,sum by (le, pod) (rate(etcd_disk_wal_fsync_duration_seconds_bucket{namespace='kube-system'}[1m28s])))`

| Labels | Value |
|---|---|
| pod=etcd-isim-dev2 | 0.003900854545454546 |

Query: `histogram_quantile(0.99,sum by (le, pod) (rate(etcd_disk_backend_commit_duration_seconds_bucket{namespace='kube-system'}[1m28s])))`

| Labels | Value |
|---|---|
| pod=etcd-isim-dev2 | 0.007430769230769237 |

Query: `sum by (pod) (rate(etcd_disk_wal_write_bytes_total{namespace='kube-system'}[1m28s]))`

| Labels | Value |
|---|---|
| pod=etcd-isim-dev2 | 421929.80000000005 |

Query: `histogram_quantile(0.99,sum by (le, pod, To) (rate(etcd_network_peer_round_trip_time_seconds_bucket{namespace='kube-system', ConnectionType='ROUND_TRIPPER_RAFT_MESSAGE'}[1m28s])))`

_No samples returned._

Query: `sum by (pod, To) (rate(etcd_network_peer_sent_failures_total{namespace="kube-system"}[1m28s]))`

_No samples returned._

Query: `sum by (pod, From) (rate(etcd_network_peer_received_failures_total{namespace="kube-system"}[1m28s]))`

_No samples returned._

| Metric | p99 / rate | Guidance |
|---|---|---|
| WAL fsync | 3.90 ms | Healthy (< 10 ms) |
| Backend commit | 7.43 ms | Healthy (< 25 ms) |
| WAL write rate | 0.42 MB/s | No threshold |
| Peer RTT, peer failures | No samples | Expected: a single member has no peers |

The window (`[1m28s]`) covers the benchmark load, so these figures are under load, not idle. The node is a VM, so fsync latency also depends on the hypervisor's disk cache mode.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run.
