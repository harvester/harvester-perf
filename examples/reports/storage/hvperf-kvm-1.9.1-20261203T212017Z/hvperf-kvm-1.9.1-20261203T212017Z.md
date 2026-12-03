# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T21:36:27Z | 20261203142017 |

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [storage-kbench](#storage-kbench)
  - [kbench pod pvc](#kbench-pod-pvc)
  - [longhorn monitoring](#longhorn-monitoring)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

Both storage cases passed, and the kbench volume stayed healthy and attached for the whole run. The Longhorn volume reached about 15.6k/19.9k random 4K read/write IOPS, 500.57/317.46 MiB/s sequential read/write bandwidth, and about 0.45 ms latency at queue depth 1. The run has no local-disk baseline, so these figures cannot be called good or bad. They are the baseline for this cluster. The node is a VM with virtual disks, so the results reflect the hypervisor's storage, and Longhorn's datapath used about 1.96 cores during the run.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| storage-kbench | PASS | 2 | 0 | 0 | 2 |

## Failures

No errors.

## storage-kbench

<details><summary>Parameters</summary>

```
CPUIdleProf=disabled
BandwidthBlockSize=128K
BandwidthIoDepth=16
BandwidthNumJobs=4
IOPSBlockSize=4K
IOPSIoDepth=32
IOPSNumJobs=4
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

Result: PASS | Duration: 15m13s

**fio summary**

| Test | Direction | Block size / iodepth / jobs | IOPS | Bandwidth | Mean latency | p99 completion latency | Disk util |
|---|---|---|---|---|---|---|---|
| rand-read-iops | read | 4K / 32 / 4 | 15582 | 60.87 MiB/s | 8.21 ms | 19.01 ms | sdd 100.0% |
| rand-write-iops | write | 4K / 32 / 4 | 19922 | 77.83 MiB/s | 6.42 ms | 14.48 ms | sdd 100.0% |
| seq-read-bandwidth | read | 128K / 16 / 4 | 4004 | 500.57 MiB/s | 15.98 ms | 217.06 ms | sdd 99.9% |
| seq-write-bandwidth | write | 128K / 16 / 4 | 2539 | 317.46 MiB/s | 25.20 ms | 44.30 ms | sdd 100.0% |
| rand-read-lat | read | 4K / 1 / 1 | 2016 | 7.87 MiB/s | 0.49 ms | 1.27 ms | sdd 96.1% |
| rand-write-lat | write | 4K / 1 / 1 | 2303 | 8.99 MiB/s | 0.43 ms | 1.22 ms | sdd 94.0% |

Command on isim-dev2: `cat /temp/test_device-read-iops.json`

<details><summary>stdout</summary>

```json
{
  "fio version": "fio-3.42",
  "timestamp": 1796333004,
  "timestamp_ms": 1796333004937,
  "time": "Thu Dec  3 21:23:24 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203142017.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-read-iops",
      "groupid": 0,
      "job_start": 1796332944687,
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
        "io_bytes": 3830431744,
        "io_kbytes": 3740656,
        "bw_bytes": 63825636,
        "bw": 62329,
        "iops": 15582.364115,
        "runtime": 60014,
        "total_ios": 935160,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 3277,
          "max": 20583760,
          "mean": 12289.133293,
          "stddev": 46672.472582,
          "N": 935164
        },
        "clat_ns": {
          "min": 675028,
          "max": 47124975,
          "mean": 8199432.432466,
          "stddev": 4327164.594323,
          "N": 935164,
          "percentile": {
            "1.000000": 1531904,
            "5.000000": 2310144,
            "10.000000": 2998272,
            "20.000000": 4227072,
            "30.000000": 5341184,
            "40.000000": 6455296,
            "50.000000": 7569408,
            "60.000000": 8716288,
            "70.000000": 10027008,
            "80.000000": 11993088,
            "90.000000": 14614528,
            "95.000000": 16187392,
            "99.000000": 19005440,
            "99.500000": 20316160,
            "99.900000": 25296896,
            "99.950000": 27656192,
            "99.990000": 34340864
          }
        },
        "lat_ns": {
          "min": 684526,
          "max": 47137248,
          "mean": 8211721.56576,
          "stddev": 4327259.107661,
          "N": 935164
        },
        "bw_min": 36912,
        "bw_max": 92578,
        "bw_agg": 100.0,
        "bw_mean": 62379.658333,
        "bw_dev": 3246.915448,
        "bw_samples": 480,
        "iops_min": 9226,
        "iops_max": 23143,
        "iops_mean": 15594.375,
        "iops_stddev": 811.724331,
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
      "job_runtime": 240038,
      "usr_cpu": 1.446021,
      "sys_cpu": 5.0517,
      "ctx": 841293,
      "majf": 0,
      "minf": 266,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.1,
        "4": 0.1,
        "8": 0.1,
        "16": 0.1,
        "32": 99.987168,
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
        "4": 99.999572,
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
        "500": 0.0,
        "750": 0.01,
        "1000": 0.024488
      },
      "latency_ms": {
        "2": 3.05306,
        "4": 15.198362,
        "10": 51.153172,
        "20": 30.011977,
        "50": 0.558728,
        "100": 0.0,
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
      "read_ios": 935014,
      "write_ios": 4,
      "read_sectors": 7480264,
      "write_sectors": 40,
      "read_merges": 19,
      "write_merges": 1,
      "read_ticks": 7633524,
      "write_ticks": 138,
      "in_queue": 7633662,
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
  "timestamp": 1796333126,
  "timestamp_ms": 1796333126325,
  "time": "Thu Dec  3 21:25:26 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203142017.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-write-iops",
      "groupid": 0,
      "job_start": 1796333066072,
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
        "io_bytes": 4896944128,
        "io_kbytes": 4782172,
        "bw_bytes": 81607574,
        "bw": 79694,
        "iops": 19921.657834,
        "runtime": 60006,
        "total_ios": 1195419,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 3517,
          "max": 16706933,
          "mean": 13645.262837,
          "stddev": 56985.000169,
          "N": 1195419
        },
        "clat_ns": {
          "min": 103017,
          "max": 56388933,
          "mean": 6409082.727809,
          "stddev": 3129493.634925,
          "N": 1195543,
          "percentile": {
            "1.000000": 1384448,
            "5.000000": 1957888,
            "10.000000": 2473984,
            "20.000000": 3424256,
            "30.000000": 4358144,
            "40.000000": 5275648,
            "50.000000": 6193152,
            "60.000000": 7110656,
            "70.000000": 8028160,
            "80.000000": 9109504,
            "90.000000": 10420224,
            "95.000000": 11730944,
            "99.000000": 14483456,
            "99.500000": 15925248,
            "99.900000": 20054016,
            "99.950000": 22413312,
            "99.990000": 31850496
          }
        },
        "lat_ns": {
          "min": 517308,
          "max": 56400054,
          "mean": 6422728.218401,
          "stddev": 3129793.512066,
          "N": 1195543
        },
        "bw_min": 46427,
        "bw_max": 93498,
        "bw_agg": 100.0,
        "bw_mean": 79747.766667,
        "bw_dev": 1847.110246,
        "bw_samples": 480,
        "iops_min": 11604,
        "iops_max": 23372,
        "iops_mean": 19936.366667,
        "iops_stddev": 461.786452,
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
      "usr_cpu": 1.76402,
      "sys_cpu": 6.364053,
      "ctx": 1033646,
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
        "4": 99.999665,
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
        "1000": 0.077546
      },
      "latency_ms": {
        "2": 5.275138,
        "4": 20.76134,
        "10": 61.227737,
        "20": 12.556601,
        "50": 0.105319,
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
      "write_ios": 2426188,
      "read_sectors": 0,
      "write_sectors": 19410152,
      "read_merges": 0,
      "write_merges": 81,
      "read_ticks": 0,
      "write_ticks": 15196011,
      "in_queue": 15196011,
      "util": 99.986768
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
  "timestamp": 1796333306,
  "timestamp_ms": 1796333306204,
  "time": "Thu Dec  3 21:28:26 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203142017.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "seq-read-bandwidth",
      "groupid": 0,
      "job_start": 1796333245954,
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
        "io_bytes": 31502893056,
        "io_kbytes": 30764544,
        "bw_bytes": 524882004,
        "bw": 512580,
        "iops": 4004.465253,
        "runtime": 60019,
        "total_ios": 240344,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 4078,
          "max": 624271968,
          "mean": 26433.883569,
          "stddev": 1283249.60253,
          "N": 240348
        },
        "clat_ns": {
          "min": 173000,
          "max": 1408479807,
          "mean": 15952037.900216,
          "stddev": 55068411.039985,
          "N": 240348,
          "percentile": {
            "1.000000": 1318912,
            "5.000000": 1581056,
            "10.000000": 1761280,
            "20.000000": 2039808,
            "30.000000": 2277376,
            "40.000000": 2539520,
            "50.000000": 2801664,
            "60.000000": 3194880,
            "70.000000": 3817472,
            "80.000000": 5013504,
            "90.000000": 12124160,
            "95.000000": 112721920,
            "99.000000": 217055232,
            "99.500000": 316669952,
            "99.900000": 624951296,
            "99.950000": 859832320,
            "99.990000": 1266679808
          }
        },
        "lat_ns": {
          "min": 798654,
          "max": 1408488815,
          "mean": 15978471.783784,
          "stddev": 55113288.271913,
          "N": 240348
        },
        "bw_min": 6914,
        "bw_max": 1750320,
        "bw_agg": 100.0,
        "bw_mean": 522269.672597,
        "bw_dev": 128034.60744,
        "bw_samples": 469,
        "iops_min": 54,
        "iops_max": 13674,
        "iops_mean": 4079.818104,
        "iops_stddev": 1000.253458,
        "iops_samples": 469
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
      "job_runtime": 240052,
      "usr_cpu": 0.485312,
      "sys_cpu": 3.058921,
      "ctx": 181143,
      "majf": 0,
      "minf": 2066,
      "iodepth_level": {
        "1": 0.0,
        "2": 0.1,
        "4": 0.1,
        "8": 0.1,
        "16": 99.9767,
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
        "4": 99.998335,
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
        "1000": 0.03703
      },
      "latency_ms": {
        "2": 18.386979,
        "4": 53.722165,
        "10": 16.83254,
        "20": 1.824884,
        "50": 0.28584,
        "100": 2.271328,
        "250": 5.951053,
        "500": 0.453517,
        "750": 0.160187,
        "1000": 0.020804,
        "2000": 0.049928,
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
      "read_ios": 219847,
      "write_ios": 4,
      "read_sectors": 61513216,
      "write_sectors": 40,
      "read_merges": 20495,
      "write_merges": 1,
      "read_ticks": 1347755,
      "write_ticks": 213,
      "in_queue": 1347969,
      "util": 99.893447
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
  "timestamp": 1796333427,
  "timestamp_ms": 1796333427598,
  "time": "Thu Dec  3 21:30:27 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203142017.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "seq-write-bandwidth",
      "groupid": 0,
      "job_start": 1796333367346,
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
        "io_bytes": 19979436032,
        "io_kbytes": 19511168,
        "bw_bytes": 332879640,
        "bw": 325077,
        "iops": 2538.670443,
        "runtime": 60020,
        "total_ios": 152371,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 5801,
          "max": 25508366,
          "mean": 26223.233555,
          "stddev": 334220.052964,
          "N": 152371
        },
        "clat_ns": {
          "min": 1173951,
          "max": 68449346,
          "mean": 25176267.082346,
          "stddev": 5363820.949285,
          "N": 152431,
          "percentile": {
            "1.000000": 15138816,
            "5.000000": 18481152,
            "10.000000": 19791872,
            "20.000000": 21364736,
            "30.000000": 22413312,
            "40.000000": 23461888,
            "50.000000": 24510464,
            "60.000000": 25296896,
            "70.000000": 26607616,
            "80.000000": 28180480,
            "90.000000": 31326208,
            "95.000000": 34865152,
            "99.000000": 44302336,
            "99.500000": 47972352,
            "99.900000": 58458112,
            "99.950000": 62652416,
            "99.990000": 67633152
          }
        },
        "lat_ns": {
          "min": 1247553,
          "max": 88619404,
          "mean": 25202486.979945,
          "stddev": 5371334.449231,
          "N": 152431
        },
        "bw_min": 255744,
        "bw_max": 377344,
        "bw_agg": 100.0,
        "bw_mean": 325229.175,
        "bw_dev": 6238.857491,
        "bw_samples": 480,
        "iops_min": 1998,
        "iops_max": 2948,
        "iops_mean": 2540.7,
        "iops_stddev": 48.735154,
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
      "job_runtime": 240071,
      "usr_cpu": 0.657722,
      "sys_cpu": 1.048023,
      "ctx": 94869,
      "majf": 0,
      "minf": 143,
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
        "4": 99.997375,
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
        "4": 0.022314,
        "10": 0.106976,
        "20": 10.887899,
        "50": 88.663197,
        "100": 0.355054,
        "250": 0.0,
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
      "write_ios": 170852,
      "read_sectors": 0,
      "write_sectors": 77633600,
      "read_merges": 0,
      "write_merges": 132559,
      "read_ticks": 0,
      "write_ticks": 3899201,
      "in_queue": 3899201,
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
  "timestamp": 1796333607,
  "timestamp_ms": 1796333607352,
  "time": "Thu Dec  3 21:33:27 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203142017.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-read-lat",
      "groupid": 0,
      "job_start": 1796333547101,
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
        "io_bytes": 495452160,
        "io_kbytes": 483840,
        "bw_bytes": 8257398,
        "bw": 8063,
        "iops": 2015.949734,
        "runtime": 60001,
        "total_ios": 120959,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 5301,
          "max": 3297789,
          "mean": 15124.511343,
          "stddev": 21806.24972,
          "N": 120960
        },
        "clat_ns": {
          "min": 1202,
          "max": 5964391,
          "mean": 478786.126167,
          "stddev": 186931.307836,
          "N": 120959,
          "percentile": {
            "1.000000": 325632,
            "5.000000": 354304,
            "10.000000": 370688,
            "20.000000": 391168,
            "30.000000": 407552,
            "40.000000": 423936,
            "50.000000": 440320,
            "60.000000": 456704,
            "70.000000": 481280,
            "80.000000": 514048,
            "90.000000": 585728,
            "95.000000": 708608,
            "99.000000": 1269760,
            "99.500000": 1662976,
            "99.900000": 2572288,
            "99.950000": 3096576,
            "99.990000": 4177920
          }
        },
        "lat_ns": {
          "min": 279374,
          "max": 5984009,
          "mean": 493910.308807,
          "stddev": 190484.33668,
          "N": 120959
        },
        "bw_min": 5944,
        "bw_max": 9194,
        "bw_agg": 100.0,
        "bw_mean": 8067.45,
        "bw_dev": 570.915053,
        "bw_samples": 120,
        "iops_min": 1486,
        "iops_max": 2298,
        "iops_mean": 2016.75,
        "iops_stddev": 142.767323,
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
      "usr_cpu": 0.6,
      "sys_cpu": 4.218333,
      "ctx": 134059,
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
        "2": 0.013228,
        "4": 0.01,
        "10": 0.01,
        "20": 0.0,
        "50": 0.0,
        "100": 0.01,
        "250": 0.01,
        "500": 75.964583,
        "750": 19.825726,
        "1000": 2.276805
      },
      "latency_ms": {
        "2": 1.657586,
        "4": 0.230657,
        "10": 0.013228,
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
      "read_ios": 120958,
      "write_ios": 4,
      "read_sectors": 967664,
      "write_sectors": 40,
      "read_merges": 0,
      "write_merges": 1,
      "read_ticks": 58100,
      "write_ticks": 98,
      "in_queue": 58198,
      "util": 96.065994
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
  "timestamp": 1796333728,
  "timestamp_ms": 1796333728732,
  "time": "Thu Dec  3 21:35:28 2026",
  "global options": {
    "filename": "/volume/hvperf-20261203142017.perf",
    "size": "30G"
  },
  "jobs": [
    {
      "jobname": "rand-write-lat",
      "groupid": 0,
      "job_start": 1796333668481,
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
        "io_bytes": 565895168,
        "io_kbytes": 552632,
        "bw_bytes": 9431428,
        "bw": 9210,
        "iops": 2302.594957,
        "runtime": 60001,
        "total_ios": 138158,
        "short_ios": 0,
        "drop_ios": 0,
        "slat_ns": {
          "min": 6061,
          "max": 4527779,
          "mean": 33718.504951,
          "stddev": 42238.462123,
          "N": 138158
        },
        "clat_ns": {
          "min": 1062,
          "max": 8450097,
          "mean": 398297.732943,
          "stddev": 189665.978971,
          "N": 138158,
          "percentile": {
            "1.000000": 259072,
            "5.000000": 284672,
            "10.000000": 296960,
            "20.000000": 313344,
            "30.000000": 329728,
            "40.000000": 342016,
            "50.000000": 358400,
            "60.000000": 374784,
            "70.000000": 395264,
            "80.000000": 428032,
            "90.000000": 493568,
            "95.000000": 618496,
            "99.000000": 1220608,
            "99.500000": 1613824,
            "99.900000": 2408448,
            "99.950000": 2899968,
            "99.990000": 4358144
          }
        },
        "lat_ns": {
          "min": 236796,
          "max": 8609704,
          "mean": 432016.237894,
          "stddev": 196460.046828,
          "N": 138158
        },
        "bw_min": 6760,
        "bw_max": 11496,
        "bw_agg": 100.0,
        "bw_mean": 9216.208333,
        "bw_dev": 675.309837,
        "bw_samples": 120,
        "iops_min": 1690,
        "iops_max": 2874,
        "iops_mean": 2303.916667,
        "iops_stddev": 168.811196,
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
      "usr_cpu": 0.833333,
      "sys_cpu": 4.105,
      "ctx": 231525,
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
        "2": 0.016648,
        "4": 0.01,
        "10": 0.01,
        "20": 0.01,
        "50": 0.01,
        "100": 0.01,
        "250": 0.457447,
        "500": 90.032427,
        "750": 6.235614,
        "1000": 1.568494
      },
      "latency_ms": {
        "2": 1.435313,
        "4": 0.2128,
        "10": 0.016648,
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
      "write_ios": 275944,
      "read_sectors": 0,
      "write_sectors": 2207744,
      "read_merges": 0,
      "write_merges": 24,
      "read_ticks": 0,
      "write_ticks": 115618,
      "in_queue": 115618,
      "util": 93.957989
    }
  ]
}
```

</details>

| Test | Result |
|---|---|
| Random 4K read / write IOPS (QD32 x 4 jobs) | 15582 / 19922 IOPS |
| Sequential 128K read / write bandwidth (QD16 x 4 jobs) | 500.57 / 317.46 MiB/s |
| Random 4K read / write latency (QD1), mean | 0.49 / 0.43 ms |
| Random 4K read / write latency (QD1), p99 | 1.27 / 1.22 ms |

- **No baseline.** kbench gives no absolute thresholds, and this run did not test the node's local disk. Report these figures as the cluster's baseline, not as good or bad.
- **Volume:** default storage class `harvester-longhorn-r1` (`driver.longhorn.io`, V1 data engine, 1 replica), on the default Longhorn disk `/var/lib/harvester/defaultdisk` (`vdb`, a virtual disk).
- **Test size is large enough:** `TestSize=30G` is more than 25 times the highest bandwidth (500.57 MiB/s needs at least about 12.22 GiB), so caching should not inflate the results.
- **Write IOPS higher than read IOPS** (19922 versus 15582) is unusual. With no local baseline, this cannot be checked against kbench's rule that writes better than local storage are "almost impossible". A write-back cache in the hypervisor could explain it. Check the cache mode of `vdb` on the host (`/sys/block/vdb/cache_type` on the node).
- **Sequential read p99 is 217.06 ms,** far above its 15.98 ms mean. Some large reads stall for a long time.
- **Disk util** is about 100% on `sdd`, which is the Longhorn volume, not the node disk. It shows that the volume always had I/O queued, not where the limit is.
- **CPU idleness:** `CPUIdleProf=disabled`, so CPU starvation during the latency tests cannot be checked.

### longhorn monitoring

Result: PASS | Duration: 0s

Query: `min(min_over_time(longhorn_volume_robustness{namespace='longhorn-system', pvc='storage-kbench-20261203142017-pswqh', pvc_namespace='harvester-perf-system', state='healthy'}[909s]))`

| Labels | Value |
|---|---|
| - | 1 |

Query: `min(min_over_time(longhorn_volume_state{namespace='longhorn-system', pvc='storage-kbench-20261203142017-pswqh', pvc_namespace='harvester-perf-system', state='attached'}[909s]))`

| Labels | Value |
|---|---|
| - | 1 |

Query: `sum(avg_over_time(longhorn_instance_manager_cpu_usage_millicpu{namespace='longhorn-system'}[909s])) by (node)`

| Labels | Value |
|---|---|
| node=isim-dev2 | 1956.8 |

Query: `sum(avg_over_time(longhorn_instance_manager_memory_usage_bytes{namespace='longhorn-system'}[909s])) by (node)`

| Labels | Value |
|---|---|
| node=isim-dev2 | 0.38 GiB |

| Metric | Value | Meaning |
|---|---|---|
| Volume robustness (min) | 1 | Healthy for the whole run: no missing or rebuilding replicas |
| Volume attached (min) | 1 | Stayed attached on one node: no engine restart |
| Instance manager CPU (avg) | 1956.8 millicpu (1.96 cores) | Cost of the Longhorn datapath; about 17.77% of the node's 11.01 allocatable cores |
| Instance manager memory (avg) | 0.38 GiB | — |

The datapath CPU is large compared with the 4.96 cores left for VMs (see the footprint run). Heavy VM disk I/O will compete with VM CPU on this node.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run.
