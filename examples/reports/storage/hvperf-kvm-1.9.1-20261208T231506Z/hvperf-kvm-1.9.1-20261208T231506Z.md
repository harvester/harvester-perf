# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-08T23:31:23Z | 20261208161506 |

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [storage-kbench](#storage-kbench)
  - [kbench pod pvc](#kbench-pod-pvc)
  - [longhorn monitoring](#longhorn-monitoring)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

Both cases passed, and the Longhorn volume stayed healthy and attached for the whole run. The kbench volume used the default storage class `harvester-longhorn-r1` (Longhorn V1, 1 replica). On it, random 4K reached 16216 read and 19383 write IOPS, sequential 128K reached 424.81 MiB/s read and 324.20 MiB/s write, and queue-depth-1 latency was 0.47 ms read and 0.40 ms write. There is no local-disk baseline, so these figures cannot be called good or bad. They describe a single-replica volume on a virtual disk, so they are not representative of a production volume with 3 replicas across nodes.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| storage-kbench | PASS | 2 | 0 | 0 | 2 |

## Failures

No errors.

## storage-kbench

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
BandwidthBlockSize=128K
BandwidthIoDepth=16
BandwidthNumJobs=4
CPUIdleProf=disabled
IOPSBlockSize=4K
IOPSIoDepth=32
IOPSNumJobs=4
KBenchImageName=longhornio/kbench
KBenchImageTag=main-head
KBenchLimitCPU=4
KBenchLimitMem=512Mi
KBenchRequestCPU=4
KBenchRequestMem=256Mi
KBenchOutputFormat=json
LatencyBlockSize=4K
LatencyIoDepth=1
LatencyNumJobs=1
Mode=full
PVCBoundTimeout=5m0s
PVCStorageClassName=
PVCStorageSize=33Gi
SidecarContainerName=sidecar
TestSize=30G
```

</details>

### kbench pod pvc

Result: PASS | Duration: 15m21s

**fio summary**

| Test | Direction | Block size / iodepth / jobs | IOPS | Bandwidth | Mean latency | p99 completion latency | Disk util |
|---|---|---|---|---|---|---|---|
| rand-read-iops | read | 4K / 32 / 4 | 16216 | 63.34 MiB/s | 7.89 ms | 20.32 ms | sdd 99.9% |
| rand-write-iops | write | 4K / 32 / 4 | 19383 | 75.72 MiB/s | 6.60 ms | 17.17 ms | sdd 100.0% |
| seq-read-bandwidth | read | 128K / 16 / 4 | 3398 | 424.81 MiB/s | 18.83 ms | 231.74 ms | sdd 100.0% |
| seq-write-bandwidth | write | 128K / 16 / 4 | 2593 | 324.20 MiB/s | 24.68 ms | 42.73 ms | sdd 100.0% |
| rand-read-lat | read | 4K / 1 / 1 | 2126 | 8.30 MiB/s | 0.47 ms | 1.17 ms | sdd 96.2% |
| rand-write-lat | write | 4K / 1 / 1 | 2496 | 9.75 MiB/s | 0.40 ms | 1.00 ms | sdd 93.7% |

Command on isim-dev2: `cat /temp/test_device-read-iops.json`

<details><summary>stdout</summary>

```json
{
  "fio version": "fio-3.42",
  "timestamp": 1796771905,
  "timestamp_ms": 1796771905364,
  "time": "Tue Dec  8 23:18:25 2026",
  "global options": {
    "filename": "/volume/hvperf-20261208161506.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-read-iops",
      "groupid": 0,
      "job_start": 1796771845114,
      "error": 0,
      "eta": 0,
      "elapsed": 61,
      "job options": {
        "rw": "randread",
        "bs": "4K",
        "iodepth": "32",
        "numjobs": "4",
        "norandommap": "1",
        "stonewall": "1",
        "randrepeat": "0",
        "verify": "0",
        "ioengine": "libaio",
        "direct": "1",
        "time_based": "1",
        "ramp_time": "60s",
        "runtime": "60s",
        "group_reporting": "1"
      },
      "read": {
        "io_bytes": 3985833984,
        "io_kbytes": 3892416,
        "bw_bytes": 66419496,
        "bw": 64862,
        "iops": 16215.630728,
        "runtime": 60010,
        "total_ios": 973100,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 2885,
          "max": 54546219,
          "mean": 17735.548309,
          "stddev": 314594.654115,
          "N": 973104
        },
        "clat_ns": {
          "min": 467340,
          "max": 70244548,
          "mean": 7873692.886301,
          "stddev": 4516844.9903,
          "N": 973104,
          "percentile": {
            "1.000000": 1449984,
            "5.000000": 2179072,
            "10.000000": 2801664,
            "20.000000": 3948544,
            "30.000000": 5013504,
            "40.000000": 6127616,
            "50.000000": 7176192,
            "60.000000": 8290304,
            "70.000000": 9502720,
            "80.000000": 11206656,
            "90.000000": 13959168,
            "95.000000": 15925248,
            "99.000000": 20316160,
            "99.500000": 24772608,
            "99.900000": 35389440,
            "99.950000": 41156608,
            "99.990000": 55312384
          }
        },
        "lat_ns": {
          "min": 485534,
          "max": 70250720,
          "mean": 7891428.43461,
          "stddev": 4530829.244017,
          "N": 973104
        },
        "bw_min": 44590,
        "bw_max": 99456,
        "bw_agg": 100.0,
        "bw_mean": 64910.033333,
        "bw_dev": 3401.64841,
        "bw_samples": 480,
        "iops_min": 11147,
        "iops_max": 24864,
        "iops_mean": 16226.958333,
        "iops_stddev": 850.413108,
        "iops_samples": 480
      },
      "write": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "trim": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "sync": {
        "total_ios": 0,
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        }
      },
      "job_runtime": 240036,
      "usr_cpu": 1.427286,
      "sys_cpu": 5.317536,
      "ctx": 908175,
      "majf": 0,
      "minf": 266,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.1,
        "4": 0.1,
        "8": 0.1,
        "16": 0.1,
        "32": 99.987668,
        ">=64": 0.0
      },
      "iodepth_submit": {
        "0": 0.0,
        "4": 100.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "iodepth_complete": {
        "0": 0.0,
        "4": 99.999589,
        "8": 0.0,
        "16": 0.0,
        "32": 0.1,
        "64": 0.0,
        ">=64": 0.0
      },
      "latency_ns": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0
      },
      "latency_us": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.01,
        "750": 0.01,
        "1000": 0.055184
      },
      "latency_ms": {
        "2": 3.804953,
        "4": 16.658411,
        "10": 52.577433,
        "20": 25.830747,
        "50": 1.051485,
        "100": 0.019422,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0,
        "2000": 0.0,
        ">=2000": 0.0
      },
      "latency_depth": 32,
      "latency_target": 0,
      "latency_target_ns": 0,
      "latency_percentile": 100.0,
      "latency_window": 0,
      "latency_window_us": 0
    }
  ],
  "disk_util": [
    {
      "name": "sdd",
      "read_ios": 972952,
      "write_ios": 135,
      "read_sectors": 7783824,
      "write_sectors": 233728,
      "read_merges": 26,
      "write_merges": 11,
      "read_ticks": 7536732,
      "write_ticks": 7704,
      "in_queue": 7544436,
      "util": 99.913424
    }
  ]
}
```

</details>

Command on isim-dev2: `cat /temp/test_device-write-iops.json`

<details><summary>stdout</summary>

```json
{
  "fio version": "fio-3.42",
  "timestamp": 1796772026,
  "timestamp_ms": 1796772026758,
  "time": "Tue Dec  8 23:20:26 2026",
  "global options": {
    "filename": "/volume/hvperf-20261208161506.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-write-iops",
      "groupid": 0,
      "job_start": 1796771966508,
      "error": 0,
      "eta": 0,
      "elapsed": 122,
      "job options": {
        "rw": "randwrite",
        "bs": "4K",
        "iodepth": "32",
        "numjobs": "4",
        "norandommap": "1",
        "stonewall": "1",
        "randrepeat": "0",
        "verify": "0",
        "ioengine": "libaio",
        "direct": "1",
        "time_based": "1",
        "ramp_time": "60s",
        "runtime": "60s",
        "group_reporting": "1"
      },
      "read": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "write": {
        "io_bytes": 4764475392,
        "io_kbytes": 4652808,
        "bw_bytes": 79399983,
        "bw": 77539,
        "iops": 19382.678399,
        "runtime": 60006,
        "total_ios": 1163077,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 3687,
          "max": 47593096,
          "mean": 21558.35551,
          "stddev": 366441.531389,
          "N": 1163078
        },
        "clat_ns": {
          "min": 224988,
          "max": 70777930,
          "mean": 6579764.223268,
          "stddev": 3650967.589251,
          "N": 1163201,
          "percentile": {
            "1.000000": 1384448,
            "5.000000": 1957888,
            "10.000000": 2473984,
            "20.000000": 3424256,
            "30.000000": 4358144,
            "40.000000": 5275648,
            "50.000000": 6258688,
            "60.000000": 7176192,
            "70.000000": 8159232,
            "80.000000": 9240576,
            "90.000000": 10682368,
            "95.000000": 11993088,
            "99.000000": 17170432,
            "99.500000": 22675456,
            "99.900000": 34865152,
            "99.950000": 39583744,
            "99.990000": 49020928
          }
        },
        "lat_ns": {
          "min": 606305,
          "max": 70788019,
          "mean": 6601322.144279,
          "stddev": 3673444.959277,
          "N": 1163201
        },
        "bw_min": 46680,
        "bw_max": 93059,
        "bw_agg": 100.0,
        "bw_mean": 77594.083333,
        "bw_dev": 1926.887069,
        "bw_samples": 480,
        "iops_min": 11670,
        "iops_max": 23264,
        "iops_mean": 19397.975,
        "iops_stddev": 481.69807,
        "iops_samples": 480
      },
      "trim": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "sync": {
        "total_ios": 0,
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        }
      },
      "job_runtime": 240020,
      "usr_cpu": 1.745271,
      "sys_cpu": 6.43863,
      "ctx": 1040088,
      "majf": 0,
      "minf": 142,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.0,
        "4": 0.0,
        "8": 0.0,
        "16": 0.0,
        "32": 100.0,
        ">=64": 0.0
      },
      "iodepth_submit": {
        "0": 0.0,
        "4": 100.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "iodepth_complete": {
        "0": 0.0,
        "4": 99.999656,
        "8": 0.0,
        "16": 0.0,
        "32": 0.1,
        "64": 0.0,
        ">=64": 0.0
      },
      "latency_ns": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0
      },
      "latency_us": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.01,
        "500": 0.01,
        "750": 0.01,
        "1000": 0.078155
      },
      "latency_ms": {
        "2": 5.24789,
        "4": 20.857175,
        "10": 59.868693,
        "20": 13.233174,
        "50": 0.711647,
        "100": 0.01,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0,
        "2000": 0.0,
        ">=2000": 0.0
      },
      "latency_depth": 32,
      "latency_target": 0,
      "latency_target_ns": 0,
      "latency_percentile": 100.0,
      "latency_window": 0,
      "latency_window_us": 0
    }
  ],
  "disk_util": [
    {
      "name": "sdd",
      "read_ios": 0,
      "write_ios": 2397156,
      "read_sectors": 0,
      "write_sectors": 19606480,
      "read_merges": 0,
      "write_merges": 104,
      "read_ticks": 0,
      "write_ticks": 14756409,
      "in_queue": 14756410,
      "util": 99.988421
    }
  ]
}
```

</details>

Command on isim-dev2: `cat /temp/test_device-read-bandwidth.json`

<details><summary>stdout</summary>

```json
{
  "fio version": "fio-3.42",
  "timestamp": 1796772204,
  "timestamp_ms": 1796772204874,
  "time": "Tue Dec  8 23:23:24 2026",
  "global options": {
    "filename": "/volume/hvperf-20261208161506.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "seq-read-bandwidth",
      "groupid": 0,
      "job_start": 1796772144623,
      "error": 0,
      "eta": 0,
      "elapsed": 61,
      "job options": {
        "rw": "read",
        "bs": "128K",
        "iodepth": "16",
        "numjobs": "4",
        "stonewall": "1",
        "randrepeat": "0",
        "verify": "0",
        "ioengine": "libaio",
        "direct": "1",
        "time_based": "1",
        "ramp_time": "60s",
        "runtime": "60s",
        "group_reporting": "1"
      },
      "read": {
        "io_bytes": 26736721920,
        "io_kbytes": 26110080,
        "bw_bytes": 445441279,
        "bw": 435001,
        "iops": 3398.380621,
        "runtime": 60023,
        "total_ios": 203981,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 3977,
          "max": 296967021,
          "mean": 26813.288948,
          "stddev": 870977.76587,
          "N": 203985
        },
        "clat_ns": {
          "min": 194812,
          "max": 1284309637,
          "mean": 18801327.36386,
          "stddev": 59944756.332165,
          "N": 203985,
          "percentile": {
            "1.000000": 1318912,
            "5.000000": 1613824,
            "10.000000": 1810432,
            "20.000000": 2113536,
            "30.000000": 2375680,
            "40.000000": 2703360,
            "50.000000": 3096576,
            "60.000000": 3817472,
            "70.000000": 4882432,
            "80.000000": 6389760,
            "90.000000": 66846720,
            "95.000000": 107479040,
            "99.000000": 231735296,
            "99.500000": 320864256,
            "99.900000": 734003200,
            "99.950000": 826277888,
            "99.990000": 1233125376
          }
        },
        "lat_ns": {
          "min": 863287,
          "max": 1284315447,
          "mean": 18828140.652808,
          "stddev": 59948366.517953,
          "N": 203985
        },
        "bw_min": 5376,
        "bw_max": 1524111,
        "bw_agg": 100.0,
        "bw_mean": 450735.128786,
        "bw_dev": 108793.592862,
        "bw_samples": 462,
        "iops_min": 42,
        "iops_max": 11905,
        "iops_mean": 3520.933358,
        "iops_stddev": 849.918127,
        "iops_samples": 462
      },
      "write": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "trim": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "sync": {
        "total_ios": 0,
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        }
      },
      "job_runtime": 240064,
      "usr_cpu": 0.388646,
      "sys_cpu": 2.568898,
      "ctx": 149471,
      "majf": 0,
      "minf": 2066,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.1,
        "4": 0.1,
        "8": 0.1,
        "16": 99.972546,
        "32": 0.0,
        ">=64": 0.0
      },
      "iodepth_submit": {
        "0": 0.0,
        "4": 100.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "iodepth_complete": {
        "0": 0.0,
        "4": 99.998039,
        "8": 0.0,
        "16": 0.1,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "latency_ns": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0
      },
      "latency_us": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.01,
        "500": 0.01,
        "750": 0.01,
        "1000": 0.035788
      },
      "latency_ms": {
        "2": 16.076007,
        "4": 45.867998,
        "10": 24.019884,
        "20": 2.645344,
        "50": 0.497595,
        "100": 4.973993,
        "250": 4.938695,
        "500": 0.569171,
        "750": 0.28483,
        "1000": 0.071575,
        "2000": 0.018629,
        ">=2000": 0.0
      },
      "latency_depth": 16,
      "latency_target": 0,
      "latency_target_ns": 0,
      "latency_percentile": 100.0,
      "latency_window": 0,
      "latency_window_us": 0
    }
  ],
  "disk_util": [
    {
      "name": "sdd",
      "read_ios": 182640,
      "write_ios": 4,
      "read_sectors": 52204032,
      "write_sectors": 40,
      "read_merges": 21338,
      "write_merges": 1,
      "read_ticks": 1359382,
      "write_ticks": 416,
      "in_queue": 1359798,
      "util": 100.0
    }
  ]
}
```

</details>

Command on isim-dev2: `cat /temp/test_device-write-bandwidth.json`

<details><summary>stdout</summary>

```json
{
  "fio version": "fio-3.42",
  "timestamp": 1796772326,
  "timestamp_ms": 1796772326069,
  "time": "Tue Dec  8 23:25:26 2026",
  "global options": {
    "filename": "/volume/hvperf-20261208161506.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "seq-write-bandwidth",
      "groupid": 0,
      "job_start": 1796772266011,
      "error": 0,
      "eta": 0,
      "elapsed": 122,
      "job options": {
        "rw": "write",
        "bs": "128K",
        "iodepth": "16",
        "numjobs": "4",
        "stonewall": "1",
        "randrepeat": "0",
        "verify": "0",
        "ioengine": "libaio",
        "direct": "1",
        "time_based": "1",
        "ramp_time": "60s",
        "runtime": "60s",
        "group_reporting": "1"
      },
      "read": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "write": {
        "io_bytes": 20402929664,
        "io_kbytes": 19924736,
        "bw_bytes": 339946843,
        "bw": 331979,
        "iops": 2592.58889,
        "runtime": 60018,
        "total_ios": 155602,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 5770,
          "max": 307922351,
          "mean": 36886.157851,
          "stddev": 1602961.815114,
          "N": 155602
        },
        "clat_ns": {
          "min": 923553,
          "max": 333721459,
          "mean": 24641027.064178,
          "stddev": 7886262.286804,
          "N": 155662,
          "percentile": {
            "1.000000": 12517376,
            "5.000000": 18219008,
            "10.000000": 19791872,
            "20.000000": 21364736,
            "30.000000": 22151168,
            "40.000000": 23199744,
            "50.000000": 23986176,
            "60.000000": 24772608,
            "70.000000": 25821184,
            "80.000000": 27131904,
            "90.000000": 29753344,
            "95.000000": 32899072,
            "99.000000": 42729472,
            "99.500000": 48496640,
            "99.900000": 68681728,
            "99.950000": 175112192,
            "99.990000": 316669952
          }
        },
        "lat_ns": {
          "min": 2313765,
          "max": 333732439,
          "mean": 24677905.452326,
          "stddev": 8051309.483959,
          "N": 155662
        },
        "bw_min": 156120,
        "bw_max": 542976,
        "bw_agg": 100.0,
        "bw_mean": 332133.531232,
        "bw_dev": 9678.17656,
        "bw_samples": 479,
        "iops_min": 1218,
        "iops_max": 4242,
        "iops_mean": 2594.44916,
        "iops_stddev": 75.6276,
        "iops_samples": 479
      },
      "trim": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "sync": {
        "total_ios": 0,
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        }
      },
      "job_runtime": 240060,
      "usr_cpu": 0.611514,
      "sys_cpu": 1.069733,
      "ctx": 98214,
      "majf": 0,
      "minf": 142,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.0,
        "4": 0.0,
        "8": 0.0,
        "16": 100.0,
        "32": 0.0,
        ">=64": 0.0
      },
      "iodepth_submit": {
        "0": 0.0,
        "4": 100.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "iodepth_complete": {
        "0": 0.0,
        "4": 99.997429,
        "8": 0.0,
        "16": 0.1,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "latency_ns": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0
      },
      "latency_us": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.01
      },
      "latency_ms": {
        "2": 0.01,
        "4": 0.028277,
        "10": 0.762201,
        "20": 10.551921,
        "50": 88.274572,
        "100": 0.336757,
        "250": 0.044344,
        "500": 0.037917,
        "750": 0.0,
        "1000": 0.0,
        "2000": 0.0,
        ">=2000": 0.0
      },
      "latency_depth": 16,
      "latency_target": 0,
      "latency_target_ns": 0,
      "latency_percentile": 100.0,
      "latency_window": 0,
      "latency_window_us": 0
    }
  ],
  "disk_util": [
    {
      "name": "sdd",
      "read_ios": 0,
      "write_ios": 174267,
      "read_sectors": 0,
      "write_sectors": 79171904,
      "read_merges": 0,
      "write_merges": 135150,
      "read_ticks": 0,
      "write_ticks": 3837171,
      "in_queue": 3837170,
      "util": 99.978498
    }
  ]
}
```

</details>

Command on isim-dev2: `cat /temp/test_device-read-latency.json`

<details><summary>stdout</summary>

```json
{
  "fio version": "fio-3.42",
  "timestamp": 1796772504,
  "timestamp_ms": 1796772504280,
  "time": "Tue Dec  8 23:28:24 2026",
  "global options": {
    "filename": "/volume/hvperf-20261208161506.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-read-lat",
      "groupid": 0,
      "job_start": 1796772444030,
      "error": 0,
      "eta": 0,
      "elapsed": 61,
      "job options": {
        "rw": "randread",
        "bs": "4K",
        "iodepth": "1",
        "numjobs": "1",
        "stonewall": "1",
        "randrepeat": "0",
        "verify": "0",
        "ioengine": "libaio",
        "direct": "1",
        "time_based": "1",
        "ramp_time": "60s",
        "runtime": "60s",
        "group_reporting": "1"
      },
      "read": {
        "io_bytes": 522440704,
        "io_kbytes": 510196,
        "bw_bytes": 8707199,
        "bw": 8503,
        "iops": 2125.764571,
        "runtime": 60001,
        "total_ios": 127548,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 5421,
          "max": 1843489,
          "mean": 13628.074748,
          "stddev": 18091.713461,
          "N": 127549
        },
        "clat_ns": {
          "min": 1332,
          "max": 5572045,
          "mean": 454878.473194,
          "stddev": 183448.743172,
          "N": 127548,
          "percentile": {
            "1.000000": 321536,
            "5.000000": 342016,
            "10.000000": 358400,
            "20.000000": 374784,
            "30.000000": 391168,
            "40.000000": 403456,
            "50.000000": 419840,
            "60.000000": 436224,
            "70.000000": 456704,
            "80.000000": 485376,
            "90.000000": 544768,
            "95.000000": 659456,
            "99.000000": 1171456,
            "99.500000": 1613824,
            "99.900000": 2703360,
            "99.950000": 3424256,
            "99.990000": 4227072
          }
        },
        "lat_ns": {
          "min": 276488,
          "max": 5592815,
          "mean": 468506.110743,
          "stddev": 186780.513835,
          "N": 127548
        },
        "bw_min": 6340,
        "bw_max": 10016,
        "bw_agg": 100.0,
        "bw_mean": 8507.666667,
        "bw_dev": 689.391064,
        "bw_samples": 120,
        "iops_min": 1585,
        "iops_max": 2504,
        "iops_mean": 2126.816667,
        "iops_stddev": 172.373397,
        "iops_samples": 120
      },
      "write": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "trim": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "sync": {
        "total_ios": 0,
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        }
      },
      "job_runtime": 60000,
      "usr_cpu": 0.51,
      "sys_cpu": 4.251667,
      "ctx": 138281,
      "majf": 0,
      "minf": 40,
      "iodepth_level": {
        "1": 100.0,
        "2": 0.0,
        "4": 0.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        ">=64": 0.0
      },
      "iodepth_submit": {
        "0": 0.0,
        "4": 100.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "iodepth_complete": {
        "0": 0.0,
        "4": 100.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "latency_ns": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0
      },
      "latency_us": {
        "2": 0.01,
        "4": 0.01,
        "10": 0.01,
        "20": 0.0,
        "50": 0.01,
        "100": 0.01,
        "250": 0.01,
        "500": 83.596764,
        "750": 13.046069,
        "1000": 1.883213
      },
      "latency_ms": {
        "2": 1.214445,
        "4": 0.224229,
        "10": 0.016464,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0,
        "2000": 0.0,
        ">=2000": 0.0
      },
      "latency_depth": 1,
      "latency_target": 0,
      "latency_target_ns": 0,
      "latency_percentile": 100.0,
      "latency_window": 0,
      "latency_window_us": 0
    }
  ],
  "disk_util": [
    {
      "name": "sdd",
      "read_ios": 127546,
      "write_ios": 4,
      "read_sectors": 1020368,
      "write_sectors": 40,
      "read_merges": 0,
      "write_merges": 1,
      "read_ticks": 58182,
      "write_ticks": 24,
      "in_queue": 58206,
      "util": 96.201099
    }
  ]
}
```

</details>

Command on isim-dev2: `cat /temp/test_device-write-latency.json`

<details><summary>stdout</summary>

```json
{
  "fio version": "fio-3.42",
  "timestamp": 1796772625,
  "timestamp_ms": 1796772625663,
  "time": "Tue Dec  8 23:30:25 2026",
  "global options": {
    "filename": "/volume/hvperf-20261208161506.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-write-lat",
      "groupid": 0,
      "job_start": 1796772565413,
      "error": 0,
      "eta": 0,
      "elapsed": 122,
      "job options": {
        "rw": "randwrite",
        "bs": "4K",
        "iodepth": "1",
        "numjobs": "1",
        "stonewall": "1",
        "randrepeat": "0",
        "verify": "0",
        "ioengine": "libaio",
        "direct": "1",
        "time_based": "1",
        "ramp_time": "60s",
        "runtime": "60s",
        "group_reporting": "1"
      },
      "read": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "write": {
        "io_bytes": 613392384,
        "io_kbytes": 599016,
        "bw_bytes": 10223036,
        "bw": 9983,
        "iops": 2495.858402,
        "runtime": 60001,
        "total_ios": 149754,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 6011,
          "max": 4558834,
          "mean": 31533.22959,
          "stddev": 41261.339178,
          "N": 149754
        },
        "clat_ns": {
          "min": 1312,
          "max": 7348168,
          "mean": 367190.730545,
          "stddev": 161923.128505,
          "N": 149754,
          "percentile": {
            "1.000000": 244736,
            "5.000000": 264192,
            "10.000000": 276480,
            "20.000000": 292864,
            "30.000000": 305152,
            "40.000000": 317440,
            "50.000000": 333824,
            "60.000000": 350208,
            "70.000000": 370688,
            "80.000000": 399360,
            "90.000000": 460800,
            "95.000000": 552960,
            "99.000000": 995328,
            "99.500000": 1318912,
            "99.900000": 2244608,
            "99.950000": 2768896,
            "99.990000": 3850240
          }
        },
        "lat_ns": {
          "min": 230922,
          "max": 7391631,
          "mean": 398723.960135,
          "stddev": 169858.660375,
          "N": 149754
        },
        "bw_min": 6576,
        "bw_max": 11888,
        "bw_agg": 100.0,
        "bw_mean": 9988.583333,
        "bw_dev": 1062.263823,
        "bw_samples": 120,
        "iops_min": 1644,
        "iops_max": 2972,
        "iops_mean": 2497.033333,
        "iops_stddev": 265.581681,
        "iops_samples": 120
      },
      "trim": {
        "io_bytes": 0,
        "io_kbytes": 0,
        "bw_bytes": 0,
        "bw": 0,
        "iops": 0.0,
        "runtime": 0,
        "total_ios": 0,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "clat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        },
        "bw_min": 0,
        "bw_max": 0,
        "bw_agg": 0.0,
        "bw_mean": 0.0,
        "bw_dev": 0.0,
        "bw_samples": 0,
        "iops_min": 0,
        "iops_max": 0,
        "iops_mean": 0.0,
        "iops_stddev": 0.0,
        "iops_samples": 0
      },
      "sync": {
        "total_ios": 0,
        "lat_ns": {
          "min": 0,
          "max": 0,
          "mean": 0.0,
          "stddev": 0.0,
          "N": 0
        }
      },
      "job_runtime": 60000,
      "usr_cpu": 0.756667,
      "sys_cpu": 4.316667,
      "ctx": 244791,
      "majf": 0,
      "minf": 35,
      "iodepth_level": {
        "1": 100.0,
        "2": 0.0,
        "4": 0.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        ">=64": 0.0
      },
      "iodepth_submit": {
        "0": 0.0,
        "4": 100.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "iodepth_complete": {
        "0": 0.0,
        "4": 100.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.0
      },
      "latency_ns": {
        "2": 0.0,
        "4": 0.0,
        "10": 0.0,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0
      },
      "latency_us": {
        "2": 0.01,
        "4": 0.01,
        "10": 0.01,
        "20": 0.01,
        "50": 0.01,
        "100": 0.01,
        "250": 1.595283,
        "500": 91.128785,
        "750": 5.013556,
        "1000": 1.257395
      },
      "latency_ms": {
        "2": 0.833367,
        "4": 0.136891,
        "10": 0.01,
        "20": 0.0,
        "50": 0.0,
        "100": 0.0,
        "250": 0.0,
        "500": 0.0,
        "750": 0.0,
        "1000": 0.0,
        "2000": 0.0,
        ">=2000": 0.0
      },
      "latency_depth": 1,
      "latency_target": 0,
      "latency_target_ns": 0,
      "latency_percentile": 100.0,
      "latency_window": 0,
      "latency_window_us": 0
    }
  ],
  "disk_util": [
    {
      "name": "sdd",
      "read_ios": 0,
      "write_ios": 302891,
      "read_sectors": 0,
      "write_sectors": 2423320,
      "read_merges": 0,
      "write_merges": 24,
      "read_ticks": 0,
      "write_ticks": 115213,
      "in_queue": 115213,
      "util": 93.660283
    }
  ]
}
```

</details>

Setup: `TestSize` 30G, PVC 33Gi, storage class `harvester-longhorn-r1` (default; `driver.longhorn.io`, V1 data engine, `numberOfReplicas: 1`). The only Longhorn disk is `/var/lib/harvester/defaultdisk` (`vdb`, a virtio-blk virtual disk).

| Pattern | Read | Write |
|---|---|---|
| Random 4K IOPS (iodepth 32, 4 jobs) | 16216 IOPS | 19383 IOPS |
| Sequential 128K bandwidth (iodepth 16, 4 jobs) | 424.81 MiB/s | 324.20 MiB/s |
| 4K latency, mean (iodepth 1) | 0.47 ms | 0.40 ms |
| 4K latency, p99 (iodepth 1) | 1.17 ms | 1.00 ms |

- **No baseline.** The run did not test the node's local disk, so there is nothing to measure the Longhorn overhead against. These figures are not judged good or bad. To get a baseline, run fio on `vdb` directly.
- **Test size is adequate.** 30G is more than 25 times the highest bandwidth (25 × 424.81 MiB/s ≈ 10.37 GiB), so page cache should not have inflated the sequential results.
- **Writes are faster than reads.** Write IOPS and write latency both beat reads. That is unusual, and on a VM it can mean that the hypervisor caches writes (write-back) before they reach the host disk. Check `/sys/block/vdb/cache_type` on the node and the disk cache mode on the hypervisor. If writes are acknowledged from cache, the write figures are optimistic and not crash-consistent.
- **Sequential read tail.** The p99 latency for sequential reads (231.74 ms) is about 12 times its mean (18.83 ms). The other tests show a ratio of 2–3, so sequential reads had occasional long stalls.
- **CPU idleness was not measured** (`CPUIdleProf: disabled`), so CPU starvation during the latency tests cannot be ruled out.
- **Disk util** of 94–100% is for `sdd`, the Longhorn volume, not the node disk. It shows that I/O was always queued, but it does not identify the bottleneck.
- **One replica:** there was no replication traffic over the network, so a 3-replica volume will be slower on writes.

### longhorn monitoring

Result: PASS | Duration: 0s

Query: `min(min_over_time(longhorn_volume_robustness{namespace='longhorn-system', pvc='storage-kbench-20261208161506-dv4rv', pvc_namespace='harvester-perf-system', state='healthy'}[905s]))`

| Labels | Value |
|---|---|
| - | 1 |

Query: `min(min_over_time(longhorn_volume_state{namespace='longhorn-system', pvc='storage-kbench-20261208161506-dv4rv', pvc_namespace='harvester-perf-system', state='attached'}[905s]))`

| Labels | Value |
|---|---|
| - | 1 |

Query: `sum(avg_over_time(longhorn_instance_manager_cpu_usage_millicpu{namespace='longhorn-system'}[905s])) by (node)`

| Labels | Value |
|---|---|
| node=isim-dev2 | 1913.4 |

Query: `sum(avg_over_time(longhorn_instance_manager_memory_usage_bytes{namespace='longhorn-system'}[905s])) by (node)`

| Labels | Value |
|---|---|
| node=isim-dev2 | 0.32 GiB |

- **Robustness:** `longhorn_volume_robustness{state=healthy}` stayed at 1 for the whole run (905 s window), so the volume was never degraded.
- **Attachment:** `longhorn_volume_state{state=attached}` stayed at 1, so the volume never detached or reattached.
- **Instance-manager CPU:** averaged 1913.4 millicores (about 1.91 cores, 17.38% of allocatable) on `isim-dev2`. This is the CPU that the Longhorn engine and replica spend on the benchmark, and kbench does not see it. It counts on top of the 4 CPUs the kbench pod uses, and it competes with VMs on the same node.
- **Instance-manager memory:** averaged 0.32 GiB.

## Cluster health after the run

All healthy. After the run, every pod in the system namespaces was Running or Completed and fully Ready. No system pod restarted or was replaced during the run.
