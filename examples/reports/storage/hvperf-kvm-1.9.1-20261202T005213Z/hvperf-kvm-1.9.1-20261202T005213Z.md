# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-02T01:10:38Z | 20261201175218 |

Compared with the previous run: `hvperf-kvm-1.9.1-20261201T234159Z` (Run ID 20261201164204).

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [storage-kbench](#storage-kbench)
  - [kbench pod pvc](#kbench-pod-pvc)
  - [longhorn monitoring](#longhorn-monitoring)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

All cases passed, and the Longhorn volume stayed healthy and attached for the whole run. This run used `storage.yaml`, which raises the IOPS tests to 8 jobs at iodepth 128 and the bandwidth tests to 256K blocks. The deeper queue did not raise IOPS: random read fell to 14506 IOPS and random write to 17923 IOPS, while mean latency grew about 8x to 70.53 ms and 57.14 ms. This shows that the disk was already saturated at the default queue depth. Larger blocks raised sequential bandwidth only a little (342.62 MiB/s write, 103.17 MiB/s read), and the slow sequential read with a long latency tail appeared for the third time (1233.13 ms p99). Latency with one I/O at a time (0.46 ms read, 0.40 ms write) is stable across all three runs. There is no local-disk run to compare against, so these figures cannot be called good or bad.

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
KBenchLimitCPU={{4 0} {<nil>} 4 DecimalSI}
KBenchLimitMem={{536870912 0} {<nil>}  BinarySI}
KBenchRequestCPU={{4 0} {<nil>} 4 DecimalSI}
KBenchRequestMem={{268435456 0} {<nil>}  BinarySI}
LonghornNamespace=longhorn-system
MonitoringAddonName=rancher-monitoring
MonitoringNamespace=cattle-monitoring-system
NamespaceReadyTimeout=5m0s
PVCBoundTimeout=5m0s
PVCStorageClassName=
PVCStorageSize={{35433480192 0} {<nil>} 33Gi BinarySI}
```

</details>

### kbench pod pvc

Result: PASS | Duration: 17m30s

**fio summary**

| Test | Direction | Block size / iodepth / jobs | IOPS | Bandwidth | Mean latency | p99 completion latency | Disk util |
|---|---|---|---|---|---|---|---|
| rand-read-iops | read | 4K / 128 / 8 | 14506 (16439, -11.76%) | 56.66 MiB/s (64.21 MiB/s, -11.76%) | 70.53 ms (7.78 ms, +806.03%) | 471.86 ms (18.22 ms, +2489.93%) | sdd 100.0% |
| rand-write-iops | write | 4K / 128 / 8 | 17923 (18604, -3.66%) | 70.08 MiB/s (72.68 MiB/s, -3.58%) | 57.14 ms (6.88 ms, +730.87%) | 291.50 ms (15.40 ms, +1792.77%) | sdd 100.0% |
| seq-read-bandwidth | read | 256K / 16 / 4 | 413 (791, -47.86%) | 103.17 MiB/s (98.93 MiB/s, +4.29%) | 155.08 ms (80.83 ms, +91.86%) | 1233.13 ms (826.28 ms, +49.24%) | sdd 99.9% |
| seq-write-bandwidth | write | 256K / 16 / 4 | 1369 (2582, -46.97%) | 342.62 MiB/s (322.90 MiB/s, +6.11%) | 46.72 ms (24.78 ms, +88.55%) | 81.26 ms (43.78 ms, +85.63%) | sdd 100.0% |
| rand-read-lat | read | 4K / 1 / 1 | 2143 (2066, +3.73%) | 8.37 MiB/s (8.07 MiB/s, +3.73%) | 0.46 ms (0.48 ms, -3.59%) | 1.12 ms (1.16 ms, -2.84%) | sdd 96.3% |
| rand-write-lat | write | 4K / 1 / 1 | 2473 (2404, +2.87%) | 9.66 MiB/s (9.39 MiB/s, +2.87%) | 0.40 ms (0.41 ms, -2.81%) | 1.06 ms (1.11 ms, -4.44%) | sdd 93.8% |

Metric cells: value in this run (previous run, change).

Command on isim-dev2: `cat /temp/test_device-read-iops.json`

<details><summary>stdout</summary>

```json
{
  "fio version": "fio-3.42",
  "timestamp": 1796173051,
  "timestamp_ms": 1796173051900,
  "time": "Wed Dec  2 00:57:31 2026",
  "global options": {
    "filename": "/volume/hvperf-20261201175218.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-read-iops",
      "groupid": 0,
      "job_start": 1796172991650,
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
        "io_bytes": 3566170112,
        "io_kbytes": 3482588,
        "bw_bytes": 59417353,
        "bw": 58024,
        "iops": 14506.056415,
        "runtime": 60019,
        "total_ios": 870639,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 3377,
          "max": 817720918,
          "mean": 502504.601108,
          "stddev": 8890120.348975,
          "N": 870647
        },
        "clat_ns": {
          "min": 566247,
          "max": 1027715548,
          "mean": 70026310.515447,
          "stddev": 103367229.603345,
          "N": 870647,
          "percentile": {
            "1.000000": 1826816,
            "5.000000": 3489792,
            "10.000000": 5275648,
            "20.000000": 8290304,
            "30.000000": 11993088,
            "40.000000": 15532032,
            "50.000000": 19791872,
            "60.000000": 29229056,
            "70.000000": 68681728,
            "80.000000": 123207680,
            "90.000000": 208666624,
            "95.000000": 287309824,
            "99.000000": 471859200,
            "99.500000": 566231040,
            "99.900000": 700448768,
            "99.950000": 734003200,
            "99.990000": 943718400
          }
        },
        "lat_ns": {
          "min": 573381,
          "max": 1164936646,
          "mean": 70528815.116555,
          "stddev": 104055693.994759,
          "N": 870647
        },
        "bw_min": 4540,
        "bw_max": 252580,
        "bw_agg": 100.0,
        "bw_mean": 58248.927801,
        "bw_dev": 6043.695978,
        "bw_samples": 956,
        "iops_min": 1134,
        "iops_max": 63143,
        "iops_mean": 14561.296989,
        "iops_stddev": 1510.926572,
        "iops_samples": 956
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
      "job_runtime": 480123,
      "usr_cpu": 0.430931,
      "sys_cpu": 3.048386,
      "ctx": 1245552,
      "majf": 0,
      "minf": 1305,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.1,
        "4": 0.1,
        "8": 0.1,
        "16": 0.1,
        "32": 0.1,
        ">=64": 99.94303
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
        "4": 99.99908,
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
        "2": 1.367731,
        "4": 4.945908,
        "10": 18.711314,
        "20": 25.384459,
        "50": 15.378819,
        "100": 10.426595,
        "250": 16.857389,
        "500": 6.107583,
        "750": 0.776556,
        "1000": 0.031701,
        "2000": 0.01,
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
      "read_ios": 870386,
      "write_ios": 4,
      "read_sectors": 6963352,
      "write_sectors": 40,
      "read_merges": 33,
      "write_merges": 1,
      "read_ticks": 10504713,
      "write_ticks": 247,
      "in_queue": 10504960,
      "util": 100.0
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
  "timestamp": 1796173173,
  "timestamp_ms": 1796173173194,
  "time": "Wed Dec  2 00:59:33 2026",
  "global options": {
    "filename": "/volume/hvperf-20261201175218.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-write-iops",
      "groupid": 0,
      "job_start": 1796173113056,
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
        "io_bytes": 4414013440,
        "io_kbytes": 4310560,
        "bw_bytes": 73483609,
        "bw": 71761,
        "iops": 17923.303589,
        "runtime": 60068,
        "total_ios": 1076617,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 3597,
          "max": 384098662,
          "mean": 427127.747655,
          "stddev": 5847215.078628,
          "N": 1076624
        },
        "clat_ns": {
          "min": 697757,
          "max": 719247511,
          "mean": 56716847.368381,
          "stddev": 66302393.239224,
          "N": 1077633,
          "percentile": {
            "1.000000": 1810432,
            "5.000000": 2801664,
            "10.000000": 3981312,
            "20.000000": 6979584,
            "30.000000": 10420224,
            "40.000000": 15663104,
            "50.000000": 29229056,
            "60.000000": 47972352,
            "70.000000": 70778880,
            "80.000000": 101187584,
            "90.000000": 147849216,
            "95.000000": 193986560,
            "99.000000": 291504128,
            "99.500000": 325058560,
            "99.900000": 400556032,
            "99.950000": 421527552,
            "99.990000": 549453824
          }
        },
        "lat_ns": {
          "min": 791328,
          "max": 773210107,
          "mean": 57144151.055629,
          "stddev": 66662647.327174,
          "N": 1077633
        },
        "bw_min": 14752,
        "bw_max": 166798,
        "bw_agg": 99.903378,
        "bw_mean": 71692.423319,
        "bw_dev": 3934.383655,
        "bw_samples": 953,
        "iops_min": 3688,
        "iops_max": 41699,
        "iops_mean": 17922.77402,
        "iops_stddev": 983.594337,
        "iops_samples": 953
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
      "job_runtime": 480183,
      "usr_cpu": 0.517928,
      "sys_cpu": 3.827707,
      "ctx": 1321835,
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
        "4": 99.999257,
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
        "2": 1.631592,
        "4": 8.455746,
        "10": 18.906166,
        "20": 14.766811,
        "50": 17.477896,
        "100": 18.484103,
        "250": 18.310876,
        "500": 2.035729,
        "750": 0.019877,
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
      "write_ios": 2170474,
      "read_sectors": 0,
      "write_sectors": 17364472,
      "read_merges": 0,
      "write_merges": 85,
      "read_ticks": 0,
      "write_ticks": 14985004,
      "in_queue": 14985004,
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
  "timestamp": 1796173362,
  "timestamp_ms": 1796173362579,
  "time": "Wed Dec  2 01:02:42 2026",
  "global options": {
    "filename": "/volume/hvperf-20261201175218.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "seq-read-bandwidth",
      "groupid": 0,
      "job_start": 1796173301828,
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
        "io_bytes": 6554910720,
        "io_kbytes": 6401280,
        "bw_bytes": 108181124,
        "bw": 105645,
        "iops": 412.612226,
        "runtime": 60592,
        "total_ios": 25001,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 2304,
          "max": 643064146,
          "mean": 937777.845951,
          "stddev": 14194829.205519,
          "N": 25005
        },
        "clat_ns": {
          "min": 986233,
          "max": 1454889765,
          "mean": 154137870.894421,
          "stddev": 271279064.122531,
          "N": 25005,
          "percentile": {
            "1.000000": 4292608,
            "5.000000": 8847360,
            "10.000000": 10027008,
            "20.000000": 11468800,
            "30.000000": 12779520,
            "40.000000": 14221312,
            "50.000000": 16187392,
            "60.000000": 22937600,
            "70.000000": 73924608,
            "80.000000": 219152384,
            "90.000000": 624951296,
            "95.000000": 826277888,
            "99.000000": 1233125376,
            "99.500000": 1249902592,
            "99.900000": 1434451968,
            "99.950000": 1451229184,
            "99.990000": 1451229184
          }
        },
        "lat_ns": {
          "min": 1008474,
          "max": 1454899473,
          "mean": 155075648.740372,
          "stddev": 271353139.29684,
          "N": 25005
        },
        "bw_min": 2562,
        "bw_max": 492282,
        "bw_agg": 100.0,
        "bw_mean": 127181.285621,
        "bw_dev": 24301.095241,
        "bw_samples": 402,
        "iops_min": 10,
        "iops_max": 1921,
        "iops_mean": 496.45104,
        "iops_stddev": 94.853156,
        "iops_samples": 402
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
      "job_runtime": 242360,
      "usr_cpu": 0.070969,
      "sys_cpu": 0.252104,
      "ctx": 16814,
      "majf": 0,
      "minf": 1941,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.1,
        "4": 0.1,
        "8": 0.127995,
        "16": 99.776009,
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
        "4": 99.983967,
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
        "2": 0.25199,
        "4": 0.623975,
        "10": 8.807648,
        "20": 48.702052,
        "50": 9.075637,
        "100": 3.583857,
        "250": 12.711492,
        "500": 3.25987,
        "750": 7.795688,
        "1000": 2.655894,
        "2000": 2.543898,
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
      "read_ios": 15560,
      "write_ios": 4,
      "read_sectors": 12769792,
      "write_sectors": 40,
      "read_merges": 9411,
      "write_merges": 1,
      "read_ticks": 1812700,
      "write_ticks": 879,
      "in_queue": 1813579,
      "util": 99.887724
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
  "timestamp": 1796173483,
  "timestamp_ms": 1796173483955,
  "time": "Wed Dec  2 01:04:43 2026",
  "global options": {
    "filename": "/volume/hvperf-20261201175218.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "seq-write-bandwidth",
      "groupid": 0,
      "job_start": 1796173423697,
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
        "io_bytes": 21567373312,
        "io_kbytes": 21061888,
        "bw_bytes": 359258629,
        "bw": 350838,
        "iops": 1369.463462,
        "runtime": 60033,
        "total_ios": 82213,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 5781,
          "max": 684559708,
          "mean": 125459.083673,
          "stddev": 5604570.243479,
          "N": 82213
        },
        "clat_ns": {
          "min": 1466611,
          "max": 1027996296,
          "mean": 46590448.382933,
          "stddev": 24455612.359878,
          "N": 82273,
          "percentile": {
            "1.000000": 11599872,
            "5.000000": 30539776,
            "10.000000": 35913728,
            "20.000000": 39583744,
            "30.000000": 42205184,
            "40.000000": 43778048,
            "50.000000": 45350912,
            "60.000000": 46923776,
            "70.000000": 49020928,
            "80.000000": 51642368,
            "90.000000": 56885248,
            "95.000000": 62652416,
            "99.000000": 81264640,
            "99.500000": 88604672,
            "99.900000": 396361728,
            "99.950000": 450887680,
            "99.990000": 985661440
          }
        },
        "lat_ns": {
          "min": 2521447,
          "max": 1087359699,
          "mean": 46715837.829944,
          "stddev": 25224114.1915,
          "N": 82273
        },
        "bw_min": 65557,
        "bw_max": 857600,
        "bw_agg": 100.0,
        "bw_mean": 351226.419678,
        "bw_dev": 18495.572563,
        "bw_samples": 479,
        "iops_min": 256,
        "iops_max": 3350,
        "iops_mean": 1371.707213,
        "iops_stddev": 72.245996,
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
      "job_runtime": 240099,
      "usr_cpu": 0.563101,
      "sys_cpu": 0.640569,
      "ctx": 54891,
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
        "4": 99.995135,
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
        "4": 0.034058,
        "10": 0.188535,
        "20": 2.812207,
        "50": 71.984966,
        "100": 24.71142,
        "250": 0.058385,
        "500": 0.243271,
        "750": 0.021894,
        "1000": 0.01,
        "2000": 0.01,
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
      "write_ios": 94662,
      "read_sectors": 0,
      "write_sectors": 85232704,
      "read_merges": 0,
      "write_merges": 72003,
      "read_ticks": 0,
      "write_ticks": 3888625,
      "in_queue": 3888625,
      "util": 99.990903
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
  "timestamp": 1796173666,
  "timestamp_ms": 1796173666217,
  "time": "Wed Dec  2 01:07:46 2026",
  "global options": {
    "filename": "/volume/hvperf-20261201175218.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-read-lat",
      "groupid": 0,
      "job_start": 1796173605968,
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
        "io_bytes": 526667776,
        "io_kbytes": 514324,
        "bw_bytes": 8777649,
        "bw": 8571,
        "iops": 2142.964284,
        "runtime": 60001,
        "total_ios": 128580,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 5401,
          "max": 1972277,
          "mean": 13280.851704,
          "stddev": 17869.153271,
          "N": 128581
        },
        "clat_ns": {
          "min": 1062,
          "max": 8500002,
          "mean": 451478.728193,
          "stddev": 161367.133592,
          "N": 128580,
          "percentile": {
            "1.000000": 325632,
            "5.000000": 346112,
            "10.000000": 358400,
            "20.000000": 378880,
            "30.000000": 391168,
            "40.000000": 403456,
            "50.000000": 419840,
            "60.000000": 432128,
            "70.000000": 452608,
            "80.000000": 481280,
            "90.000000": 536576,
            "95.000000": 643072,
            "99.000000": 1122304,
            "99.500000": 1449984,
            "99.900000": 2211840,
            "99.950000": 2637824,
            "99.990000": 3588096
          }
        },
        "lat_ns": {
          "min": 281475,
          "max": 8522325,
          "mean": 464759.094105,
          "stddev": 164732.736322,
          "N": 128580
        },
        "bw_min": 6560,
        "bw_max": 10096,
        "bw_agg": 100.0,
        "bw_mean": 8576.383333,
        "bw_dev": 600.835947,
        "bw_samples": 120,
        "iops_min": 1640,
        "iops_max": 2524,
        "iops_mean": 2143.991667,
        "iops_stddev": 150.168449,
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
      "usr_cpu": 0.571667,
      "sys_cpu": 4.166667,
      "ctx": 139679,
      "majf": 0,
      "minf": 37,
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
        "10": 0.0,
        "20": 0.0,
        "50": 0.01,
        "100": 0.01,
        "250": 0.01,
        "500": 84.703686,
        "750": 12.062529,
        "1000": 1.852543
      },
      "latency_ms": {
        "2": 1.210142,
        "4": 0.149323,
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
      "read_ios": 128580,
      "write_ios": 4,
      "read_sectors": 1028640,
      "write_sectors": 40,
      "read_merges": 0,
      "write_merges": 1,
      "read_ticks": 58144,
      "write_ticks": 203,
      "in_queue": 58348,
      "util": 96.272744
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
  "timestamp": 1796173787,
  "timestamp_ms": 1796173787578,
  "time": "Wed Dec  2 01:09:47 2026",
  "global options": {
    "filename": "/volume/hvperf-20261201175218.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-write-lat",
      "groupid": 0,
      "job_start": 1796173727328,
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
        "io_bytes": 607830016,
        "io_kbytes": 593584,
        "bw_bytes": 10130331,
        "bw": 9892,
        "iops": 2473.225446,
        "runtime": 60001,
        "total_ios": 148396,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 6022,
          "max": 4768264,
          "mean": 30525.965208,
          "stddev": 40974.699488,
          "N": 148396
        },
        "clat_ns": {
          "min": 1453,
          "max": 6992443,
          "mean": 371778.534934,
          "stddev": 171520.038712,
          "N": 148396,
          "percentile": {
            "1.000000": 250880,
            "5.000000": 272384,
            "10.000000": 284672,
            "20.000000": 301056,
            "30.000000": 313344,
            "40.000000": 325632,
            "50.000000": 337920,
            "60.000000": 350208,
            "70.000000": 370688,
            "80.000000": 395264,
            "90.000000": 452608,
            "95.000000": 552960,
            "99.000000": 1056768,
            "99.500000": 1400832,
            "99.900000": 2375680,
            "99.950000": 2998272,
            "99.990000": 4227072
          }
        },
        "lat_ns": {
          "min": 236422,
          "max": 7168999,
          "mean": 402304.500142,
          "stddev": 179662.782695,
          "N": 148396
        },
        "bw_min": 8048,
        "bw_max": 11238,
        "bw_agg": 100.0,
        "bw_mean": 9897.85,
        "bw_dev": 746.56273,
        "bw_samples": 120,
        "iops_min": 2012,
        "iops_max": 2809,
        "iops_mean": 2474.35,
        "iops_stddev": 186.636106,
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
      "usr_cpu": 0.766667,
      "sys_cpu": 4.298333,
      "ctx": 236839,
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
        "50": 0.0,
        "100": 0.01,
        "250": 0.814712,
        "500": 92.224184,
        "750": 4.549988,
        "1000": 1.25812
      },
      "latency_ms": {
        "2": 0.956899,
        "4": 0.154991,
        "10": 0.014825,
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
      "write_ios": 301691,
      "read_sectors": 0,
      "write_sectors": 2413720,
      "read_merges": 0,
      "write_merges": 24,
      "read_ticks": 0,
      "write_ticks": 115827,
      "in_queue": 115827,
      "util": 93.79827
    }
  ]
}
```

</details>

This run is compared with `hvperf-kvm-1.9.1-20261201T234159Z`, which ran 70 minutes earlier with the same hvperf (`1.9+d370e36`) and Harvester (`v1.9.1`). The cancelled run `hvperf-kvm-1.9.1-20261202T004941Z` in between is not used. This run used `storage.yaml`, which changes three parameters:

| Parameter | Previous run | This run | Tests affected |
|---|---|---|---|
| `IOPSIoDepth` | 32 | 128 | random IOPS |
| `IOPSNumJobs` | 4 | 8 | random IOPS |
| `BandwidthBlockSize` | 128K | 256K | sequential bandwidth |

The IOPS and bandwidth changes below therefore come from the new parameters. They are not growth or a regression. Only the two latency tests are like-for-like.

- **Random IOPS: the disk is already saturated.** The IOPS tests now keep 1024 I/Os in flight (8 jobs x 128), against 128 before. IOPS did not rise; it fell by 11.76% (read) and 3.66% (write). Mean latency grew by about 8x to 70.53 ms (read) and 57.14 ms (write), and p99 latency reached 471.86 ms and 291.50 ms. IOPS x mean latency is about 1024 for both tests, so the extra I/Os only wait in the queue. For this disk, iodepth 32 with 4 jobs is already past the point of saturation.
- **Sequential bandwidth: larger blocks help a little.** With 256K blocks, sequential write rose by 6.11% to 342.62 MiB/s, and sequential read by 4.29% to 103.17 MiB/s. IOPS halved and mean latency about doubled, as expected for blocks twice as large. Bandwidth is close to the disk's limit at 128K already.
- **Sequential read is still the weak spot.** Sequential write is 3.32x sequential read, and the read p99 latency is 1233.13 ms, against 81.26 ms for write. All three runs show this pattern. The cause is either the physical disk or Longhorn's read path; a fio run on the host's raw disk would tell them apart.
- **Latency with one I/O at a time is stable (like-for-like).** Read mean latency is 0.46 ms and write 0.40 ms, within 4% of the previous run. Over three runs, read stays between 0.46 and 0.51 ms, and write between 0.40 and 0.42 ms. This is the most repeatable figure for this disk.
- **Writes are still faster than reads.** As in the earlier runs, this fits the physical disk's own write cache: fio uses `direct=1` without `fsync`, so the disk can acknowledge writes from its cache, while reads must come from the flash.
- **The disk is the bottleneck:** `sdd` was at 94-100% utilisation in every test.
- **Test size is large enough:** `TestSize` is 30G, more than 25x the highest bandwidth (342.62 MiB/s needs at least 8.36 GiB).
- **CPU idleness not checked:** `CPUIdleProf=disabled`.


### longhorn monitoring

Result: PASS | Duration: 0s

Query: `min(min_over_time(longhorn_volume_robustness{namespace='longhorn-system', pvc='storage-kbench-20261201175218-ddpch', pvc_namespace='harvester-perf-system', state='healthy'}[1048s]))`

| Labels | Value | Previous |
|---|---|---|
| - | 1 | 1 |

Query: `min(min_over_time(longhorn_volume_state{namespace='longhorn-system', pvc='storage-kbench-20261201175218-ddpch', pvc_namespace='harvester-perf-system', state='attached'}[1048s]))`

| Labels | Value | Previous |
|---|---|---|
| - | 1 | 1 |

Query: `sum(avg_over_time(longhorn_instance_manager_cpu_usage_millicpu{namespace='longhorn-system'}[1048s])) by (node)`

| Labels | Value | Previous |
|---|---|---|
| node=isim-dev2 | 1478.6470588235295 | 1789.4666666666667 |

Query: `sum(avg_over_time(longhorn_instance_manager_memory_usage_bytes{namespace='longhorn-system'}[1048s])) by (node)`

| Labels | Value | Previous | Change |
|---|---|---|---|
| node=isim-dev2 | 0.43 GiB | 0.40 GiB | +0.03 GiB |

- **Volume health:** `robustness=healthy` and `state=attached` stayed at a minimum of `1` for the whole run, as in the previous run. No replica was lost or rebuilt, and the volume never detached.
- **Datapath cost:** the Longhorn instance managers used a mean of 1.48 cores (previous run 1.79 cores) and 0.43 GiB (previous run 0.40 GiB) on `isim-dev2`. CPU is lower because the disk completed fewer I/Os per second, not because Longhorn got cheaper; the parameters changed, so this is not like-for-like. About 13% of the node's 11.01 allocatable cores went to the storage datapath.


## Cluster health after the run

All healthy. No pod was not Ready or in `CrashLoopBackOff`, and no restart count changed during the run (compared with a snapshot taken before the run). The test namespace `harvester-perf-system` was deleted within the 300 s wait.
