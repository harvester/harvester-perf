# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T22:15:35Z | 20261203145912 |

Compared with the previous run: `hvperf-kvm-1.9.1-20261203T212017Z` (Run ID 20261203142017).

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [storage-kbench](#storage-kbench)
  - [kbench pod pvc](#kbench-pod-pvc)
  - [longhorn monitoring](#longhorn-monitoring)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

Both storage cases passed, and the volume stayed healthy and attached. The like-for-like latency tests (4K, queue depth 1) are unchanged from the previous run, at about 0.5 ms mean and 1.1–1.3 ms p99. The heavier IOPS settings in `storage.yaml` gave no more IOPS but about 8–10 times the latency, so the volume was already saturated. Sequential read at 256K dropped to 85.87 MiB/s with a 1.85 s p99. That is far below the previous run's 500.57 MiB/s at 128K and below this run's own write bandwidth; it is the main finding to investigate. Compared with `hvperf-kvm-1.9.1-20261203T212017Z`, 39 minutes earlier: Harvester v1.9.1 in both, but the `hvperf` binary changed (`1.9+38d82d9` to `0.0.1+b0d470d`) and this run used `storage.yaml` (`IOPSIoDepth=128`, `IOPSNumJobs=8`, `BandwidthBlockSize=256K`), so only the latency tests are like-for-like.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| storage-kbench | PASS | 2 | 0 | 0 | 2 |

## Failures

No errors.

## storage-kbench

<details><summary>Parameters</summary>

```
CPUIdleProf=disabled
BandwidthBlockSize=256K
BandwidthIoDepth=16
BandwidthNumJobs=4
IOPSBlockSize=4K
IOPSIoDepth=128
IOPSNumJobs=8
LatencyBlockSize=4K
LatencyIoDepth=1
LatencyNumJobs=1
Mode=full
TestSize=30G
DefaultPrimaryContainerName=hvperf
DefaultSidecarContainerName=sidecar
JobActiveDeadline=1h0m0s
JobPodTTLAfterFinished=5m0s
JobPodReadyTimeout=1h0m0s
JobSuspend=false
KBenchImageName=longhornio/kbench
KBenchImageTag=main-head
KBenchOutputFormat=json
KBenchLimitCPU={i:{value:4 scale:0} d:{Dec:<nil>} s:4 Format:DecimalSI}
KBenchLimitMem={i:{value:536870912 scale:0} d:{Dec:<nil>} s: Format:BinarySI}
KBenchRequestCPU={i:{value:4 scale:0} d:{Dec:<nil>} s:4 Format:DecimalSI}
KBenchRequestMem={i:{value:268435456 scale:0} d:{Dec:<nil>} s: Format:BinarySI}
LonghornNamespace=longhorn-system
MonitoringAddonName=rancher-monitoring
MonitoringNamespace=cattle-monitoring-system
NamespaceReadyTimeout=5m0s
PVCBoundTimeout=5m0s
PVCStorageClassName=
PVCStorageSize={i:{value:35433480192 scale:0} d:{Dec:<nil>} s:33Gi Format:BinarySI}
```

</details>

### kbench pod pvc

Result: PASS | Duration: 15m27s

**fio summary**

| Test | Direction | Block size / iodepth / jobs | IOPS | Bandwidth | Mean latency | p99 completion latency | Disk util |
|---|---|---|---|---|---|---|---|
| rand-read-iops | read | 4K / 128 / 8 | 14381 (15582, -7.71%) | 56.18 MiB/s (60.87 MiB/s, -7.71%) | 71.14 ms (8.21 ms, +766.38%) | 455.08 ms (19.01 ms, +2294.48%) | sdd 99.9% |
| rand-write-iops | write | 4K / 128 / 8 | 16416 (19922, -17.60%) | 64.19 MiB/s (77.83 MiB/s, -17.52%) | 62.38 ms (6.42 ms, +871.20%) | 320.86 ms (14.48 ms, +2115.38%) | sdd 100.0% |
| seq-read-bandwidth | read | 256K / 16 / 4 | 343 (4004, -91.42%) | 85.87 MiB/s (500.57 MiB/s, -82.85%) | 186.31 ms (15.98 ms, +1066.03%) | 1853.88 ms (217.06 ms, +754.11%) | sdd 99.9% |
| seq-write-bandwidth | write | 256K / 16 / 4 | 1373 (2539, -45.91%) | 343.55 MiB/s (317.46 MiB/s, +8.22%) | 46.58 ms (25.20 ms, +84.83%) | 78.12 ms (44.30 ms, +76.33%) | sdd 100.0% |
| rand-read-lat | read | 4K / 1 / 1 | 2002 (2016, -0.68%) | 7.82 MiB/s (7.87 MiB/s, -0.68%) | 0.50 ms (0.49 ms, +0.71%) | 1.27 ms (1.27 ms, 0.00%) | sdd 96.0% |
| rand-write-lat | write | 4K / 1 / 1 | 2369 (2303, +2.89%) | 9.25 MiB/s (8.99 MiB/s, +2.89%) | 0.42 ms (0.43 ms, -2.79%) | 1.11 ms (1.22 ms, -9.40%) | sdd 93.9% |

Metric cells: value in this run (previous run, change).

Command on isim-dev2: `cat /temp/test_device-read-iops.json`

<details><summary>stdout</summary>

```json
{
  "fio version": "fio-3.42",
  "timestamp": 1796335355,
  "timestamp_ms": 1796335355867,
  "time": "Thu Dec  3 22:02:35 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203145912.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-read-iops",
      "groupid": 0,
      "job_start": 1796335295617,
      "error": 0,
      "eta": 0,
      "elapsed": 61,
      "job options": {
        "rw": "randread",
        "bs": "4K",
        "iodepth": "128",
        "numjobs": "8",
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
        "io_bytes": 3535015936,
        "io_kbytes": 3452164,
        "bw_bytes": 58904169,
        "bw": 57523,
        "iops": 14380.7675,
        "runtime": 60013,
        "total_ios": 863033,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 3137,
          "max": 903366859,
          "mean": 510855.732253,
          "stddev": 8630986.112101,
          "N": 863041
        },
        "clat_ns": {
          "min": 445717,
          "max": 1168886242,
          "mean": 70633627.553349,
          "stddev": 100981135.053078,
          "N": 863041,
          "percentile": {
            "1.000000": 2007040,
            "5.000000": 3457024,
            "10.000000": 5079040,
            "20.000000": 8454144,
            "30.000000": 12124160,
            "40.000000": 16056320,
            "50.000000": 21626880,
            "60.000000": 36962304,
            "70.000000": 73924608,
            "80.000000": 123207680,
            "90.000000": 204472320,
            "95.000000": 283115520,
            "99.000000": 455081984,
            "99.500000": 513802240,
            "99.900000": 767557632,
            "99.950000": 817889280,
            "99.990000": 1082130432
          }
        },
        "lat_ns": {
          "min": 525957,
          "max": 1375171939,
          "mean": 71144483.285602,
          "stddev": 101647999.655725,
          "N": 863041
        },
        "bw_min": 4570,
        "bw_max": 253830,
        "bw_agg": 100.0,
        "bw_mean": 57566.15,
        "bw_dev": 5901.823471,
        "bw_samples": 960,
        "iops_min": 1142,
        "iops_max": 63456,
        "iops_mean": 14390.608333,
        "iops_stddev": 1475.454166,
        "iops_samples": 960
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
      "job_runtime": 480078,
      "usr_cpu": 0.475548,
      "sys_cpu": 3.369869,
      "ctx": 1192048,
      "majf": 0,
      "minf": 1305,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.1,
        "4": 0.1,
        "8": 0.1,
        "16": 0.1,
        "32": 0.1,
        ">=64": 99.942528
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
        "4": 99.999072,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.1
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
        "1000": 0.01
      },
      "latency_ms": {
        "2": 0.995443,
        "4": 5.698623,
        "10": 17.468625,
        "20": 23.477318,
        "50": 16.345609,
        "100": 11.998614,
        "250": 17.282885,
        "500": 6.141364,
        "750": 0.474258,
        "1000": 0.094666,
        "2000": 0.01935,
        ">=2000": 0.0
      },
      "latency_depth": 128,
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
      "read_ios": 862876,
      "write_ios": 127,
      "read_sectors": 6903280,
      "write_sectors": 217344,
      "read_merges": 34,
      "write_merges": 11,
      "read_ticks": 10046327,
      "write_ticks": 9294,
      "in_queue": 10055620,
      "util": 99.916737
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
  "timestamp": 1796335477,
  "timestamp_ms": 1796335477369,
  "time": "Thu Dec  3 22:04:37 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203145912.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-write-iops",
      "groupid": 0,
      "job_start": 1796335417012,
      "error": 0,
      "eta": 0,
      "elapsed": 122,
      "job options": {
        "rw": "randwrite",
        "bs": "4K",
        "iodepth": "128",
        "numjobs": "8",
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
        "io_bytes": 4041965568,
        "io_kbytes": 3947232,
        "bw_bytes": 67307759,
        "bw": 65730,
        "iops": 16415.523213,
        "runtime": 60052,
        "total_ios": 985785,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 3386,
          "max": 409317077,
          "mean": 466403.79875,
          "stddev": 6279471.137846,
          "N": 985792
        },
        "clat_ns": {
          "min": 740586,
          "max": 619641051,
          "mean": 61911393.550886,
          "stddev": 72619671.4282,
          "N": 986801,
          "percentile": {
            "1.000000": 1941504,
            "5.000000": 3031040,
            "10.000000": 4358144,
            "20.000000": 7634944,
            "30.000000": 11337728,
            "40.000000": 17432576,
            "50.000000": 32899072,
            "60.000000": 52166656,
            "70.000000": 76021760,
            "80.000000": 109576192,
            "90.000000": 162529280,
            "95.000000": 210763776,
            "99.000000": 320864256,
            "99.500000": 362807296,
            "99.900000": 467664896,
            "99.950000": 509607936,
            "99.990000": 591396864
          }
        },
        "lat_ns": {
          "min": 789850,
          "max": 727917036,
          "mean": 62377844.977342,
          "stddev": 73011115.955647,
          "N": 986801
        },
        "bw_min": 9413,
        "bw_max": 164106,
        "bw_agg": 99.896192,
        "bw_mean": 65662.840336,
        "bw_dev": 3956.65864,
        "bw_samples": 952,
        "iops_min": 2353,
        "iops_max": 41026,
        "iops_mean": 16415.260504,
        "iops_stddev": 989.162159,
        "iops_samples": 952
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
      "job_runtime": 480162,
      "usr_cpu": 0.557937,
      "sys_cpu": 3.612531,
      "ctx": 1199865,
      "majf": 0,
      "minf": 284,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.0,
        "4": 0.0,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        ">=64": 100.0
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
        "4": 99.999188,
        "8": 0.0,
        "16": 0.0,
        "32": 0.0,
        "64": 0.0,
        ">=64": 0.1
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
        "750": 0.01,
        "1000": 0.01
      },
      "latency_ms": {
        "2": 1.146903,
        "4": 7.531257,
        "10": 17.933525,
        "20": 15.29441,
        "50": 17.060211,
        "100": 18.664618,
        "250": 19.607318,
        "500": 2.810045,
        "750": 0.052243,
        "1000": 0.0,
        "2000": 0.0,
        ">=2000": 0.0
      },
      "latency_depth": 128,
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
      "write_ios": 1983022,
      "read_sectors": 0,
      "write_sectors": 16289240,
      "read_merges": 0,
      "write_merges": 93,
      "read_ticks": 0,
      "write_ticks": 14546922,
      "in_queue": 14546922,
      "util": 100.0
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
  "timestamp": 1796335654,
  "timestamp_ms": 1796335654834,
  "time": "Thu Dec  3 22:07:34 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203145912.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "seq-read-bandwidth",
      "groupid": 0,
      "job_start": 1796335594584,
      "error": 0,
      "eta": 0,
      "elapsed": 61,
      "job options": {
        "rw": "read",
        "bs": "256K",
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
        "io_bytes": 5421662208,
        "io_kbytes": 5294592,
        "bw_bytes": 90041389,
        "bw": 87931,
        "iops": 343.414213,
        "runtime": 60213,
        "total_ios": 20678,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 2455,
          "max": 98266026,
          "mean": 35320.116043,
          "stddev": 929603.293193,
          "N": 20682
        },
        "clat_ns": {
          "min": 1964156,
          "max": 3077353241,
          "mean": 186278638.942124,
          "stddev": 368467880.468149,
          "N": 20682,
          "percentile": {
            "1.000000": 4177920,
            "5.000000": 7569408,
            "10.000000": 9240576,
            "20.000000": 11075584,
            "30.000000": 12386304,
            "40.000000": 13697024,
            "50.000000": 15532032,
            "60.000000": 18219008,
            "70.000000": 58982400,
            "80.000000": 219152384,
            "90.000000": 624951296,
            "95.000000": 1027604480,
            "99.000000": 1853882368,
            "99.500000": 1853882368,
            "99.900000": 2466250752,
            "99.950000": 2667577344,
            "99.990000": 3070230528
          }
        },
        "lat_ns": {
          "min": 1971790,
          "max": 3077361867,
          "mean": 186313959.058167,
          "stddev": 368464385.629324,
          "N": 20682
        },
        "bw_min": 2048,
        "bw_max": 565760,
        "bw_agg": 100.0,
        "bw_mean": 107021.055239,
        "bw_dev": 30898.816193,
        "bw_samples": 395,
        "iops_min": 8,
        "iops_max": 2210,
        "iops_mean": 417.84073,
        "iops_stddev": 120.666285,
        "iops_samples": 395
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
      "job_runtime": 240841,
      "usr_cpu": 0.052732,
      "sys_cpu": 0.207606,
      "ctx": 12484,
      "majf": 0,
      "minf": 1939,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.1,
        "4": 0.1,
        "8": 0.154754,
        "16": 99.729181,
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
        "4": 99.980607,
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
        "1000": 0.0
      },
      "latency_ms": {
        "2": 0.01,
        "4": 0.87049,
        "10": 12.409324,
        "20": 50.241803,
        "50": 6.05958,
        "100": 1.242867,
        "250": 12.0708,
        "500": 2.500242,
        "750": 6.51417,
        "1000": 3.070897,
        "2000": 4.657124,
        ">=2000": 0.377212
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
      "read_ios": 11663,
      "write_ios": 4,
      "read_sectors": 10556416,
      "write_sectors": 40,
      "read_merges": 8986,
      "write_merges": 1,
      "read_ticks": 1963501,
      "write_ticks": 1755,
      "in_queue": 1965255,
      "util": 99.883469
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
  "timestamp": 1796335776,
  "timestamp_ms": 1796335776221,
  "time": "Thu Dec  3 22:09:36 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203145912.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "seq-write-bandwidth",
      "groupid": 0,
      "job_start": 1796335715971,
      "error": 0,
      "eta": 0,
      "elapsed": 122,
      "job options": {
        "rw": "write",
        "bs": "256K",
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
        "io_bytes": 21632385024,
        "io_kbytes": 21125376,
        "bw_bytes": 360233551,
        "bw": 351790,
        "iops": 1373.182795,
        "runtime": 60051,
        "total_ios": 82461,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 5771,
          "max": 47970839,
          "mean": 44917.279672,
          "stddev": 802510.276815,
          "N": 82461
        },
        "clat_ns": {
          "min": 2048099,
          "max": 131029443,
          "mean": 46537504.883242,
          "stddev": 9131336.200794,
          "N": 82521,
          "percentile": {
            "1.000000": 27131904,
            "5.000000": 34340864,
            "10.000000": 37486592,
            "20.000000": 40108032,
            "30.000000": 42205184,
            "40.000000": 43778048,
            "50.000000": 45350912,
            "60.000000": 46923776,
            "70.000000": 49020928,
            "80.000000": 51642368,
            "90.000000": 56885248,
            "95.000000": 62652416,
            "99.000000": 78118912,
            "99.500000": 83361792,
            "99.900000": 95944704,
            "99.950000": 107479040,
            "99.990000": 121110528
          }
        },
        "lat_ns": {
          "min": 5336781,
          "max": 131075590,
          "mean": 46582407.439052,
          "stddev": 9119253.658667,
          "N": 82521
        },
        "bw_min": 277925,
        "bw_max": 401296,
        "bw_agg": 100.0,
        "bw_mean": 352076.633333,
        "bw_dev": 5420.766894,
        "bw_samples": 480,
        "iops_min": 1084,
        "iops_max": 1566,
        "iops_mean": 1374.55,
        "iops_stddev": 21.163572,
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
      "job_runtime": 240178,
      "usr_cpu": 0.537518,
      "sys_cpu": 0.638277,
      "ctx": 52840,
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
        "4": 99.995149,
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
        "1000": 0.0
      },
      "latency_ms": {
        "2": 0.0,
        "4": 0.01,
        "10": 0.061847,
        "20": 0.177053,
        "50": 73.879773,
        "100": 25.863135,
        "250": 0.086101,
        "500": 0.0,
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
      "write_ios": 91507,
      "read_sectors": 0,
      "write_sectors": 84515904,
      "read_merges": 0,
      "write_merges": 73785,
      "read_ticks": 0,
      "write_ticks": 3940303,
      "in_queue": 3940303,
      "util": 100.0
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
  "timestamp": 1796335956,
  "timestamp_ms": 1796335956534,
  "time": "Thu Dec  3 22:12:36 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203145912.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-read-lat",
      "groupid": 0,
      "job_start": 1796335896283,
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
        "io_bytes": 492072960,
        "io_kbytes": 480540,
        "bw_bytes": 8201079,
        "bw": 8008,
        "iops": 2002.199963,
        "runtime": 60001,
        "total_ios": 120134,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 5159,
          "max": 2436824,
          "mean": 14991.226562,
          "stddev": 24508.674659,
          "N": 120135
        },
        "clat_ns": {
          "min": 1032,
          "max": 6977398,
          "mean": 482409.203123,
          "stddev": 192394.908445,
          "N": 120134,
          "percentile": {
            "1.000000": 337920,
            "5.000000": 362496,
            "10.000000": 378880,
            "20.000000": 399360,
            "30.000000": 415744,
            "40.000000": 428032,
            "50.000000": 444416,
            "60.000000": 460800,
            "70.000000": 481280,
            "80.000000": 514048,
            "90.000000": 577536,
            "95.000000": 684032,
            "99.000000": 1269760,
            "99.500000": 1646592,
            "99.900000": 2801664,
            "99.950000": 3555328,
            "99.990000": 4423680
          }
        },
        "lat_ns": {
          "min": 291856,
          "max": 7029206,
          "mean": 497399.960419,
          "stddev": 195411.437317,
          "N": 120134
        },
        "bw_min": 5130,
        "bw_max": 9058,
        "bw_agg": 100.0,
        "bw_mean": 8013.95,
        "bw_dev": 572.534918,
        "bw_samples": 120,
        "iops_min": 1282,
        "iops_max": 2264,
        "iops_mean": 2003.366667,
        "iops_stddev": 143.185543,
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
      "usr_cpu": 0.501667,
      "sys_cpu": 4.178333,
      "ctx": 133428,
      "majf": 0,
      "minf": 42,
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
        "2": 0.010821,
        "4": 0.010821,
        "10": 0.01,
        "20": 0.0,
        "50": 0.01,
        "100": 0.01,
        "250": 0.012486,
        "500": 76.486257,
        "750": 19.558992,
        "1000": 2.054373
      },
      "latency_ms": {
        "2": 1.589891,
        "4": 0.250554,
        "10": 0.019145,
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
      "read_ios": 120134,
      "write_ios": 4,
      "read_sectors": 961072,
      "write_sectors": 40,
      "read_merges": 0,
      "write_merges": 1,
      "read_ticks": 58163,
      "write_ticks": 126,
      "in_queue": 58290,
      "util": 96.04262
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
  "timestamp": 1796336077,
  "timestamp_ms": 1796336077953,
  "time": "Thu Dec  3 22:14:37 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203145912.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-write-lat",
      "groupid": 0,
      "job_start": 1796336017702,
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
        "io_bytes": 582246400,
        "io_kbytes": 568600,
        "bw_bytes": 9703944,
        "bw": 9476,
        "iops": 2369.127181,
        "runtime": 60001,
        "total_ios": 142150,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 6052,
          "max": 3820015,
          "mean": 32529.397242,
          "stddev": 42392.259245,
          "N": 142150
        },
        "clat_ns": {
          "min": 1232,
          "max": 5283586,
          "mean": 387416.778811,
          "stddev": 170287.145662,
          "N": 142150,
          "percentile": {
            "1.000000": 254976,
            "5.000000": 276480,
            "10.000000": 288768,
            "20.000000": 309248,
            "30.000000": 321536,
            "40.000000": 337920,
            "50.000000": 350208,
            "60.000000": 366592,
            "70.000000": 387072,
            "80.000000": 415744,
            "90.000000": 481280,
            "95.000000": 593920,
            "99.000000": 1105920,
            "99.500000": 1433600,
            "99.900000": 2211840,
            "99.950000": 2637824,
            "99.990000": 4177920
          }
        },
        "lat_ns": {
          "min": 236751,
          "max": 5334052,
          "mean": 419946.176053,
          "stddev": 177843.922851,
          "N": 142150
        },
        "bw_min": 7040,
        "bw_max": 10848,
        "bw_agg": 100.0,
        "bw_mean": 9482.658333,
        "bw_dev": 731.670777,
        "bw_samples": 120,
        "iops_min": 1760,
        "iops_max": 2712,
        "iops_mean": 2370.541667,
        "iops_stddev": 182.928461,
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
      "usr_cpu": 0.798333,
      "sys_cpu": 4.143333,
      "ctx": 234887,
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
        "2": 0.012663,
        "4": 0.01,
        "10": 0.01,
        "20": 0.01,
        "50": 0.01,
        "100": 0.01,
        "250": 0.673936,
        "500": 90.74147,
        "750": 5.665142,
        "1000": 1.563841
      },
      "latency_ms": {
        "2": 1.166374,
        "4": 0.1414,
        "10": 0.012663,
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
      "write_ios": 287030,
      "read_sectors": 0,
      "write_sectors": 2296432,
      "read_merges": 0,
      "write_merges": 24,
      "read_ticks": 0,
      "write_ticks": 115555,
      "in_queue": 115556,
      "util": 93.933129
    }
  ]
}
```

</details>

**What changed:** `storage.yaml` raised the random IOPS load from 4 jobs × iodepth 32 (128 I/Os in flight) to 8 jobs × iodepth 128 (1024 in flight), and the sequential block size from 128K to 256K. The latency tests, `TestSize=30G`, the storage class and the kbench pod size are the same. No run measured a local-disk baseline, so the figures cannot be called good or bad in absolute terms.

| Test | This run | Previous run | Like-for-like? |
|---|---|---|---|
| Random 4K read / write IOPS | 14381 / 16416 | 15582 / 19922 | No (8× more I/Os in flight) |
| Random 4K read / write p99 | 455.08 / 320.86 ms | 19.01 / 14.48 ms | No |
| Sequential read / write bandwidth | 85.87 / 343.55 MiB/s | 500.57 / 317.46 MiB/s | No (256K vs 128K) |
| Sequential read / write p99 | 1853.88 / 78.12 ms | 217.06 / 44.30 ms | No |
| QD1 random read / write, mean | 0.50 / 0.42 ms | 0.49 / 0.43 ms | **Yes** |
| QD1 random read / write, p99 | 1.27 / 1.11 ms | 1.27 / 1.22 ms | **Yes** |

- **Latency at queue depth 1 is unchanged** (within ±10%). This is the only like-for-like comparison, and it shows the same storage path.
- **The IOPS tests are saturated.** Eight times more I/Os in flight gave 7.71% fewer read IOPS and 17.60% fewer write IOPS, while mean latency rose about 8–10 times. The extra I/Os only wait in the queue. The previous run's settings (iodepth 32 × 4 jobs) already reached the volume's IOPS limit.
- **Sequential read is the outlier.** At 256K, reads gave 85.87 MiB/s, with a 186.31 ms mean and a 1853.88 ms p99. Writes on the same volume gave 343.55 MiB/s. A larger block size alone should not cut read bandwidth by 82.85%. Possible causes, none of which this data can confirm: contention for the host's disk during this test, or host-side caching that inflated the previous run's reads. Repeat the test (or rerun with `BandwidthBlockSize=128K`) before you draw a conclusion; check the host's disk activity during the run.
- **Write IOPS are still higher than read IOPS** (16416 versus 14381), as in the previous run. A write-back cache in the hypervisor could explain it; check the cache mode of `vdb` on the host.
- **Test size:** `TestSize=30G` is more than 25 times the highest bandwidth (343.55 MiB/s needs at least about 8.39 GiB).
- **Disk util** is about 100% on `sdd`, the Longhorn volume. It shows that I/O was always queued, not where the limit is.
- **CPU idleness:** `CPUIdleProf=disabled`, so CPU starvation during the latency tests cannot be checked.

### longhorn monitoring

Result: PASS | Duration: 0s

Query: `min(min_over_time(longhorn_volume_robustness{namespace='longhorn-system', pvc='storage-kbench-20261203145912-sdtrz', pvc_namespace='harvester-perf-system', state='healthy'}[918s]))`

| Labels | Value | Previous |
|---|---|---|
| - | 1 | 1 |

Query: `min(min_over_time(longhorn_volume_state{namespace='longhorn-system', pvc='storage-kbench-20261203145912-sdtrz', pvc_namespace='harvester-perf-system', state='attached'}[918s]))`

| Labels | Value | Previous |
|---|---|---|
| - | 1 | 1 |

Query: `sum(avg_over_time(longhorn_instance_manager_cpu_usage_millicpu{namespace='longhorn-system'}[918s])) by (node)`

| Labels | Value | Previous |
|---|---|---|
| node=isim-dev2 | 1593.4375 | 1956.8 |

Query: `sum(avg_over_time(longhorn_instance_manager_memory_usage_bytes{namespace='longhorn-system'}[918s])) by (node)`

| Labels | Value | Previous | Change |
|---|---|---|---|
| node=isim-dev2 | 0.38 GiB | 0.38 GiB | +0.01 GiB |

| Metric | This run | Previous run | Meaning |
|---|---|---|---|
| Volume robustness (min) | 1 | 1 | Healthy for the whole run |
| Volume attached (min) | 1 | 1 | Stayed attached on one node: no engine restart |
| Instance manager CPU (avg) | 1593.44 millicpu (1.59 cores) | 1956.8 millicpu (1.96 cores) | Datapath CPU; about 14.47% of the 11.01 allocatable cores |
| Instance manager memory (avg) | 0.38 GiB | 0.38 GiB | Unchanged |

Datapath CPU fell by 0.36 cores, which fits the lower IOPS and the much lower sequential read bandwidth in this run. The two runs used different fio settings, so this is not a like-for-like change.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run.
