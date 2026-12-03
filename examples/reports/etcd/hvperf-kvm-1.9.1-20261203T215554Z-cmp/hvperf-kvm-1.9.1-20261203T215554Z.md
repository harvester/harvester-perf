# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T21:59:12Z | 20261203145554 |

Compared with the previous run: `hvperf-kvm-1.9.1-20261203T211750Z` (Run ID 20261203141750).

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

**`etcd check perf` failed at load `l`:** throughput was 6835 writes/s, and the slowest request took 0.616 s. Under that heavy load, backend commit p99 reached 30.05 ms, which is above etcd's 25 ms guidance but far below the 250 ms alert. WAL fsync p99 stayed healthy at 7.72 ms. etcd is fine for this single-node lab cluster's normal load, but the virtual disk cannot sustain the `l` load profile. Compared with `hvperf-kvm-1.9.1-20261203T211750Z`, 38 minutes earlier. Harvester is v1.9.1 in both runs, but the `hvperf` binary changed from `1.9+38d82d9` to `0.0.1+b0d470d`, and this run used `etcd.yaml`: `CheckPerfLoadSize=l` (was `s`) and `GRPCConnCount`/`GRPCClientCount=10` (were 1). So the serial benchmark, `check perf` and the PromQL window are not like-for-like with the previous run; only the concurrent benchmark used the same settings.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| etcd-benchmark | **ERROR** | 4 | 1 | 0 | 5 |

## Failures

| Suite | Case | Level | Subject | Error |
|---|---|---|---|---|
| etcd-benchmark | etcd check perf | command | `etcdctl check perf --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key -w json --load l` on isim-dev2 | failed to exec command 'etcdctl check perf --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key -w json --load l': command terminated with exit code 1 |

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
CheckPerfLoadSize=l
PutLoadSize=10000
PutKeySize=8
PutValSize=256
GRPCConnCount=10
GRPCClientCount=10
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
        "revision": 4692398,
        "raft_term": 16
      },
      "version": "3.6.14",
      "dbSize": 79286272,
      "leader": 13598352875543203724,
      "raftIndex": 4828905,
      "raftTerm": 16,
      "raftAppliedIndex": 4828905,
      "dbSizeInUse": 32346112,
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
    "took": "4.151121ms"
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

| Check | Value | Previous run |
|---|---|---|
| Members | 1 (`isim-dev2-5adc4934`), also the leader | same |
| Health | `true` | `true` |
| `dbSize` / `dbSizeInUse` | 75.61 MiB / 30.85 MiB (40.80% in use) | 52.41 MiB / 31.55 MiB (60.20%) |
| Quota | 2 GiB; the DB file uses 3.69% of it | 2.56% |

The file grew by 23.20 MiB while live data stayed flat. This is the benchmark writes from both runs, kept until compaction and a defragmentation. The in-use ratio is now below 0.5, but live data is far below the 100 MiB floor of the fragmentation alert, so the alert does not apply. A defragmentation would shrink the file, but it blocks the member while it runs; it is not needed at this size.

### etcd benchmark (serial)

Result: PASS | Duration: 2s

**etcd benchmark summary**

| Test | p50 | p90 | p99 |
|---|---|---|---|
| put, 10 clients | 2.07 ms (not measured) | 2.64 ms (not measured) | 5.24 ms (not measured) |
| range (linearizable), 10 clients | 0.24 ms (not measured) | 0.50 ms (not measured) | 1.32 ms (not measured) |
| range (serializable), 10 clients | 0.19 ms (not measured) | 0.39 ms (not measured) | 1.22 ms (not measured) |

Metric cells: value in this run (previous run, change).

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 10 --clients 10 put --key-size 8 --sequential-keys --total 10000 --val-size 256 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 2.0741,
        "Perc90": 2.6371,
        "Perc99": 5.2383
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

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 10 --clients 10 range hvperf-probe --consistency l --total 10000 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 0.2378,
        "Perc90": 0.4985,
        "Perc99": 1.3209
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

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 10 --clients 10 range hvperf-probe --consistency s --total 10000 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 0.186,
        "Perc90": 0.3853,
        "Perc99": 1.2156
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

With 10 gRPC connections and 10 clients, a put takes 2.07 ms at p50 and 5.24 ms at p99. Reads stay under 1.4 ms at p99. The previous run used 1 client, so the report shows `not measured` for the previous values; these figures are a new baseline for 10 clients. No source gives a threshold for them.

### etcd benchmark (concurrent)

Result: PASS | Duration: 2s

**etcd benchmark summary**

| Test | p50 | p90 | p99 |
|---|---|---|---|
| put, 500 clients | 9.46 ms (8.40 ms, +12.70%) | 16.74 ms (15.34 ms, +9.08%) | 28.34 ms (29.41 ms, -3.63%) |
| range (linearizable), 500 clients | 3.73 ms (3.94 ms, -5.32%) | 10.35 ms (11.15 ms, -7.21%) | 27.33 ms (29.07 ms, -6.01%) |
| range (serializable), 500 clients | 2.30 ms (2.20 ms, +4.57%) | 8.19 ms (6.88 ms, +18.92%) | 22.66 ms (19.90 ms, +13.86%) |

Metric cells: value in this run (previous run, change).

Command on isim-dev2: `/bin/bash -c rm -f /artifacts/*.json && benchmark --conns 100 --clients 500 put --key-size 8 --sequential-keys --total 50000 --val-size 256 --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key --report-perfdash`

<details><summary>stdout</summary>

```json
{
  "version": "v1",
  "dataItems": [
    {
      "data": {
        "Perc50": 9.4649,
        "Perc90": 16.7364,
        "Perc99": 28.3399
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
        "Perc50": 3.7324,
        "Perc90": 10.3474,
        "Perc99": 27.3268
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
        "Perc50": 2.297,
        "Perc90": 8.1864,
        "Perc99": 22.6621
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

This is the only like-for-like comparison: 500 clients over 100 connections in both runs. Put p50 rose 12.70% (8.40 to 9.46 ms) while put p99 fell 3.63% (29.41 to 28.34 ms). Range changes are between -7.21% and +18.92%. Changes move in both directions, so they look like run-to-run noise. Two runs show a difference, not a trend, and the binary changed in between.

### etcd check perf

Result: **ERROR** | Duration: 1m01s

Command on isim-dev2: `etcdctl check perf --endpoints https://127.0.0.1:2379 --cacert /host/rancher/rke2/server/tls/etcd/server-ca.crt --cert /host/rancher/rke2/server/tls/etcd/server-client.crt --key /host/rancher/rke2/server/tls/etcd/server-client.key -w json --load l`

<details><summary>stdout</summary>

```
FAIL: Throughput too low: 6835 writes/s
Slowest request took too long: 0.615754s
PASS: Stddev is 0.020603s
FAIL
```

</details>

`etcdctl check perf --load l` reports:

| Check | Result |
|---|---|
| Throughput | **FAIL**: 6835 writes/s |
| Slowest request | **FAIL**: 0.616 s |
| Stddev | PASS: 0.021 s |

The previous run used `--load s` and passed (150 writes/s, slowest 0.028 s), so the two results are not comparable. Load `l` is the heaviest profile `etcdctl` offers. This run shows that etcd on this virtual disk falls short of it. The failure is in the benchmark load, not in the cluster: etcd stayed healthy and no pod restarted.

### etcd monitoring (promql)

Result: PASS | Duration: 0s

Query: `histogram_quantile(0.99,sum by (le, pod) (rate(etcd_disk_wal_fsync_duration_seconds_bucket{namespace='kube-system'}[1m18s])))`

| Labels | Value | Previous |
|---|---|---|
| pod=etcd-isim-dev2 | 0.007717101200686107 | 0.003900854545454546 |

Query: `histogram_quantile(0.99,sum by (le, pod) (rate(etcd_disk_backend_commit_duration_seconds_bucket{namespace='kube-system'}[1m18s])))`

| Labels | Value | Previous |
|---|---|---|
| pod=etcd-isim-dev2 | 0.030049811320754734 | 0.007430769230769237 |

Query: `sum by (pod) (rate(etcd_disk_wal_write_bytes_total{namespace='kube-system'}[1m18s]))`

| Labels | Value | Previous |
|---|---|---|
| pod=etcd-isim-dev2 | 8330186.171428572 | 421929.80000000005 |

Query: `histogram_quantile(0.99,sum by (le, pod, To) (rate(etcd_network_peer_round_trip_time_seconds_bucket{namespace='kube-system', ConnectionType='ROUND_TRIPPER_RAFT_MESSAGE'}[1m18s])))`

_No samples returned._

Query: `sum by (pod, To) (rate(etcd_network_peer_sent_failures_total{namespace="kube-system"}[1m18s]))`

_No samples returned._

Query: `sum by (pod, From) (rate(etcd_network_peer_received_failures_total{namespace="kube-system"}[1m18s]))`

_No samples returned._

| Metric | p99 / rate | Previous run (load `s`) | Guidance |
|---|---|---|---|
| WAL fsync | 7.72 ms | 3.90 ms | Healthy (< 10 ms) |
| Backend commit | 30.05 ms | 7.43 ms | **Above guidance** (< 25 ms); below the 250 ms alert |
| WAL write rate | 8.33 MB/s | 0.42 MB/s | No threshold |
| Peer RTT, peer failures | No samples | No samples | Expected: a single member has no peers |

The window (`[1m18s]`) covers the benchmark load, which ended with `check perf` at load `l`. That load wrote about 20 times more WAL bytes per second than the previous run's load `s`, so the higher fsync and commit latencies come from the heavier load, not from a change in the disk. Commit p99 above 25 ms means the bbolt backend fell behind under this load. The node is a VM, so these latencies also depend on the hypervisor's disk cache mode.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run. The `check perf` failure did not affect etcd's health.
