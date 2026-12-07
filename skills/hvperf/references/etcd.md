# Etcd

> **Maintainers:** this file ships inside the `hvperf` skill, and the agent uses
> it to interpret `etcd-benchmark` results. Every threshold here cites its
> source. Do not add a threshold without one.

## How etcd writes data

Every write to etcd goes through two stores on the member's disk:

1. **Write-ahead log (WAL).** Before a member acknowledges a Raft entry, it
   appends the entry to its WAL and fsyncs it, so that the entry survives a
   crash. Each follower persists the proposal in its WAL before it confirms
   replication to the leader. WAL files are cut at 64 MB, and the next file is
   preallocated.
2. **Backend (bbolt).** After an entry is committed, etcd applies it to the
   bbolt B+tree in `member/snap/db`, which holds all applied data. etcd commits
   these changes to disk in batches, as an incremental snapshot.

A majority of members must write every request to disk before it commits.
That is why WAL fsync latency adds directly to every write.

Sources: [persistent storage files](https://etcd.io/docs/v3.6/learning/persistent-storage-files/),
[metrics](https://etcd.io/docs/v3.6/metrics/), [hardware](https://etcd.io/docs/v3.6/op-guide/hardware/).

## Metrics

### WAL fsync duration

`etcd_disk_wal_fsync_duration_seconds` (histogram): the latency of the fsync
that etcd calls when it persists log entries to disk, before it applies them.

- **Performance:** every write waits for this fsync, so it is a floor under
  write latency.
- **Reliability:** the leader may have to persist entries before it can send
  heartbeats. If fsync is slow, the leader misses heartbeats, followers start
  an election, and the cluster loses its leader for a while. etcd treats this
  as intended: "disk latency is part of leader liveness".

| Level | p99 | Source |
|---|---|---|
| Healthy | < 10 ms | [etcd FAQ](https://etcd.io/docs/v3.6/faq/), "failed to send out heartbeat on time" |
| Warning alert | > 500 ms for 10 min | [etcd mixin](https://github.com/etcd-io/etcd/blob/main/contrib/mixin/alerts/alerts.libsonnet), `etcdHighFsyncDurations` |
| Critical alert | > 1 s for 10 min | etcd mixin, `etcdHighFsyncDurations` |

Values between 10 ms and 500 ms are above the guidance but below any alert.
Report them as above the guidance, not as a failure.

### Backend commit duration

`etcd_disk_backend_commit_duration_seconds` (histogram): the latency of the
commit that etcd calls when it writes an incremental snapshot of its most
recent changes to the bbolt database.

- **Performance:** slow commits slow down the apply loop. If the average apply
  takes over 100 ms, etcd logs "apply entries took too long"; an apply should
  normally take under 50 ms.
- **Reliability:** a member that applies slowly falls behind, and reads and
  watches see changes late.

| Level | p99 | Source |
|---|---|---|
| Healthy | < 25 ms | [etcd FAQ](https://etcd.io/docs/v3.6/faq/), "apply entries took too long" |
| Warning alert | > 250 ms for 10 min | etcd mixin, `etcdHighCommitDurations` |

### WAL write rate

`rate(etcd_disk_wal_write_bytes_total[...])`: the bytes per second that etcd
writes to its WAL. It is the disk write bandwidth that etcd uses. No source
gives a threshold for it; use it to explain the fsync and commit figures
(more bytes written per second means more fsyncs competing for the disk) and to
compare runs with the same load.

The etcd hardware guide sizes disk throughput for recovery, not for steady
state: about 10 MB/s recovers 100 MB of data in 15 s, and 100 MB/s or more is
suggested for 1 GB in 15 s
([hardware](https://etcd.io/docs/v3.6/op-guide/hardware/)).

### Peer round-trip time and failures

`etcd_network_peer_round_trip_time_seconds` (histogram, per peer) and
`etcd_network_peer_sent_failures_total` / `etcd_network_peer_received_failures_total`
(counters): network latency and failures between members.

- **Reliability:** Raft heartbeats travel over this link. The default heartbeat
  interval is 100 ms and the default election timeout is 1000 ms. The election
  timeout should be at least 10 times the RTT
  ([tuning](https://etcd.io/docs/v3.6/tuning/)).

| Level | p99 | Source |
|---|---|---|
| Warning alert | RTT > 150 ms for 10 min | etcd mixin, `etcdMemberCommunicationSlow` |

A cluster with one member has no peers, so these queries return no samples.
That is not a fault.

## Database size and fragmentation

`etcdctl endpoint status` reports `dbSize` (the file on disk) and
`dbSizeInUse` (the live data). Compaction drops old revisions but leaves gaps
in the file, and deleting data does not shrink it. Only a defragmentation
returns the free space to the file system, and it blocks reads and writes on
that member while it runs
([maintenance](https://etcd.io/docs/v3.6/op-guide/maintenance/)).

| Check | Alert threshold | Source |
|---|---|---|
| Fragmentation | in use / total < 0.5, and in use > 100 MiB, for 10 min | etcd mixin, `etcdDatabaseHighFragmentationRatio` |
| Quota | DB size > 95% of `dbSizeQuota`, for 10 min | etcd mixin, `etcdDatabaseQuotaLowSpace` |

When the database exceeds its quota, etcd raises a `NOSPACE` alarm and the
cluster goes into maintenance mode until space is freed and the alarm is
disarmed. Each `etcd-benchmark` run writes many keys: `putLoadSize` serial puts
(default 10,000) and a fixed 50,000 concurrent puts, with `putValSize`-byte
values (default 256). Repeated runs grow `dbSize`; say so when the file grows while `dbSizeInUse`
stays flat.

## Disk guidance

- "Fast disks are the most critical factor for etcd deployment performance and
  stability." SSD is highly recommended.
- About 50 sequential IOPS is the minimum (for example a 7200 RPM disk); for
  heavily loaded clusters, 500 sequential IOPS. Cloud providers often publish
  concurrent IOPS, which can be 10 times the sequential figure.
- Disk activity from other processes on the same disk can cause long fsyncs.
  `ionice -c2 -n0` gives etcd the highest best-effort disk priority.

Sources: [hardware](https://etcd.io/docs/v3.6/op-guide/hardware/),
[tuning](https://etcd.io/docs/v3.6/tuning/), [FAQ](https://etcd.io/docs/v3.6/faq/).

On a node that is itself a VM, the guest's fsync goes through the hypervisor's
disk cache mode, so fsync latency depends on the host, not only on the guest's
disk. See `footprint.md` for reading the disk type.

## Reading hvperf results

- **Measurement window.** The PromQL range is sized to the benchmark load: the
  time since the load started plus one scrape interval, rounded up to whole
  seconds (e.g. `[1m25s]`). The `etcd check perf` case runs last, so the load
  ends with a steady phase and the short benchmark bursts sit inside the window.
  Rates such as the WAL write rate are averages over the whole window, which
  includes a few idle seconds at each edge, so the rate during the load is
  slightly higher.
- **Earlier runs used a different window.** Runs before this change queried a
  fixed `[5m0s]` window that started after the load had ended, so their fsync
  and commit figures describe idle traffic. With few fsyncs in the window, a
  p99 can rest on few samples. Do not compare those figures like-for-like with
  a window sized to the load.
- **Concurrent case settings are fixed.** `etcd benchmark (concurrent)` always
  runs 500 clients over 100 connections with 50,000 requests, whatever the
  config says. These are hvperf's choices, not etcd defaults (the etcd
  `benchmark` tool defaults to one client and one connection), and they are not
  configurable yet. `grpcClientCount`, `grpcConnCount` and `putLoadSize` apply
  only to `etcd benchmark (serial)`. Key size, value size and endpoints apply to
  both. Runs with different serial settings can still be compared like-for-like
  on the concurrent case, if key and value sizes match.
- **Benchmark latencies** (`etcd benchmark (serial)` and `(concurrent)`) have no
  threshold in any source above. Report them, compare them across runs, and do
  not call them healthy or unhealthy.
- **`etcdctl check perf`** prints its own PASS or FAIL for throughput, slowest
  request and standard deviation. Quote it as is.
