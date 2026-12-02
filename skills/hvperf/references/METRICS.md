# Metrics

> **Maintainers:** this file ships inside the `hvperf` skill, and the agent uses
> it to interpret metric results. When a suite adds or changes a PromQL query,
> or adds a metric, update the matching section here in the same change.

The metrics that are used in the different test suites are listed below. The list
provides a brief description of each metric, why it is important, and what to watch
for when analyzing the metric.

## Density

Metrics | Why | Watch For
------- | --- | ---------
`kubevirt_vmi_phase_transition_time_from_creation_seconds_bucket{phase="Running"}` (histogram) | Time from VMI creation to `Running` phase — the primary VM boot latency signal | p50, p95, and p99 are reported; p99 climbing relative to p50 indicates tail-latency pressure under load; compare across runs at the same concurrency level

## Etcd Benchmark

See [etcd.md](etcd.md) for what each metric means, how it affects etcd, alert thresholds and sources.

Metrics | Why | Watch For
------- | --- | ---------
`etcd_disk_wal_fsync_duration_seconds` (histogram) | Time to fsync the WAL — the single most cited etcd health signal | p99 should stay under ~10ms; this is etcd's own commonly-cited threshold, not an arbitrary number
`etcd_disk_backend_commit_duration_seconds` (histogram) | Time to commit changes to the bbolt backend store | p99 should stay under ~25ms; this is the etcd FAQ's threshold for "apply entries took too long"
`etcd_disk_wal_write_bytes_total` (counter) | Raw WAL write throughput | `rate()` of this gives you actual disk write bandwidth consumed
`etcd_network_peer_round_trip_time_seconds` (histogram, per peer) | RTT between etcd members — directly gates how fast Raft consensus rounds complete | High p99 RTT causes heartbeat misses → disruptive leader elections, independent of disk health
`etcd_network_peer_sent_failures_total` / `peer_received_failures_total` | Peer connection failures | Rising counts indicate network instability between members

## Resource Footprint

Metrics | Why | Watch For
------- | --- | ---------
`container_cpu_usage_seconds_total` | Per-namespace, per-node idle CPU usage of Harvester control-plane containers | Higher idle usage across releases may signal increased background activity; cross-reference with `kube_pod_container_resource_requests` to confirm footprint growth
`container_memory_working_set_bytes` | Per-namespace, per-node working-set memory of Harvester control-plane containers | Higher idle memory usage across releases may signal increased background consumption; cross-reference with `kube_pod_container_resource_requests` to confirm footprint growth
`kube_pod_container_resource_requests` | CPU and memory reserved by Harvester control-plane pods, per namespace and node | An increase across releases is the primary footprint regression signal — requests are what the scheduler locks away from users, regardless of actual usage
`kube_node_status_allocatable` | CPU and memory available for user workloads after node-level reservations | A decrease across releases means users have less schedulable capacity — the direct user-visible impact of footprint growth
`node_memory_MemTotal_bytes` / `node_memory_MemAvailable_bytes` | Host memory capacity and available memory | A sustained drop in `MemAvailable` across releases without a change in `MemTotal` indicates the control plane is consuming more host memory

## Storage

Metrics | Why | Watch For
------- | --- | ---------
`longhorn_volume_robustness{state="healthy"}` | Confirm every replica was present and in sync for the whole run | `1` for the whole run. Any sample below `1` during the run means the volume was unhealthy due to either missing replica, replicas rebuild, unhealthy volume etc.
`longhorn_volume_state{state="attached"}` | Confirm whether the volume stayed attached to the same node throughout | Any sample below `1`. More than one `node` label value in the window means a detach and reattach happened, which implies the engine restarted, so `kbench` might see I/O errors or stalls.
`longhorn_instance_manager_cpu_usage_millicpu` | CPU used by the Longhorn datapath (engine and replica) processes on each node. This is the cost invisible to `kbench` and is spread across nodes holding a replica | Look for spikes in CPU usage that correlate with `kbench` I/O latency spikes.
`longhorn_instance_manager_memory_usage_bytes` | Memory footprint of Longhorn datapath on each node. It reports how Longhorn's memory cost scales with the increase in number of volumes | Memory that keeps growing during the run, doesn't return to baseline afterwards, large spikes above the baseline, uneven usage across nodes.
