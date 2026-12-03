# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T22:22:13Z | 20261203151535 |

Compared with the previous run: `hvperf-kvm-1.9.1-20261203T213627Z` (Run ID 20261203143628).

## Contents

- [Summary](#summary)
- [Failures](#failures)
- [network-benchmark](#network-benchmark)
  - [netperf TCP_STREAM](#netperf-tcp_stream)
  - [netperf TCP_CRR](#netperf-tcp_crr)
  - [netperf TCP_RR](#netperf-tcp_rr)
  - [netperf UDP_STREAM](#netperf-udp_stream)
  - [netperf UDP_RR](#netperf-udp_rr)
  - [iperf3 TCP_STREAM](#iperf3-tcp_stream)
  - [iperf3 UDP_STREAM](#iperf3-udp_stream)
- [Cluster health after the run](#cluster-health-after-the-run)

## Summary

All 7 network cases passed. With `network.yaml` (64 KiB messages, 4 streams), iperf3 TCP reached 68041.84 Mbit/s and UDP 21705.00 Mbit/s, so the 1 Gbit/s of the previous run was the sender's per-call CPU limit with 1024-byte messages, not a network limit. All traffic is still pod-to-pod on the one node, through memory and the kernel, so these figures show the node's CPU and pod network path, not a NIC or traffic between nodes. netperf latency is unchanged (p99 about 50 µs), but the 60 s tests caught rare stalls of up to 50.62 ms. Compared with `hvperf-kvm-1.9.1-20261203T213627Z`, 39 minutes earlier: Harvester v1.9.1 in both, but the `hvperf` binary changed (`1.9+38d82d9` to `0.0.1+b0d470d`) and this run used `network.yaml`, so no case is fully like-for-like.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| network-benchmark | PASS | 7 | 0 | 0 | 7 |

## Failures

No errors.

## network-benchmark

<details><summary>Parameters</summary>

```
DefaultPrimaryContainerName=hvperf
JobActiveDeadline=1h0m0s
JobPodImageName=registry.suse.com/bci/bci-base
JobPodImageTag=15.7
JobPodNode=
JobPodTTLAfterFinished=5m0s
JobPodReadyTimeout=1h0m0s
JobSuspend=false
NamespaceReadyTimeout=5m0s
IPerfBinLocalPath=/home/isim/.hvperf/tools/iperf3
IPerfClientMessageSizeBytes=65507
IPerfClientParallelStreams=4
IPerfIPFamily=-4
IPerfOutputFormat=-J
IPerfRemoteCopyTargetDir=/usr/local/bin/
IPerfServerPort=22865
IPerfTestDurationSeconds=10
NetPerfIPFamily=-4
NetPerfClientLocalPath=/home/isim/.hvperf/tools/netperf
NetPerfOutputFormat=-k
NetPerfServerLocalPath=/home/isim/.hvperf/tools/netserver
NetPerfRemoteCopyTargetDir=/usr/local/bin/
NetPerfTestStartWaitSeconds=2
NetPerfTestLengthSeconds=60
```

</details>

### netperf TCP_STREAM

Result: PASS | Duration: 1m03s

**network summary**

| Metric | Value |
|---|---|
| Test length | 60 s (10 s) |
| Message size (bytes) | 1024 (1024) |
| Throughput | 1077.32 Mbit/s (1116.76 Mbit/s, -3.53%) |
| Send calls/s | 131509 (136325, -3.53%) |
| Receive calls/s | 115931 (115844, +0.08%) |
| Retransmissions | 12 (3, +300.00%) |

Cells: value in this run (previous run, change). Rows without a number show the test settings.

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.136 -l 60 -t TCP_STREAM -- -k THROUGHPUT,THROUGHPUT_UNITS,LOCAL_SEND_CALLS,REMOTE_RECV_CALLS,LOCAL_TRANSPORT_RETRANS -m 1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED TCP STREAM TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.136 () port 42424 AF_INET : demo
THROUGHPUT=1077.32
THROUGHPUT_UNITS=10^6bits/s
LOCAL_SEND_CALLS=7890533
REMOTE_RECV_CALLS=6955885
LOCAL_TRANSPORT_RETRANS=12
```

</details>

TCP bulk throughput is 1077.32 Mbit/s with 1024-byte sends, 3.53% lower than in the previous run, with 12 retransmissions in 60 s. Test length changed from 10 s to 60 s, so the runs are not strictly like-for-like; the message size is the same. The test is still bound by system calls per second (131509 send calls/s), not by the network.

### netperf TCP_CRR

Result: PASS | Duration: 1m05s

**network summary**

| Metric | Value |
|---|---|
| Test length | 60 s (10 s) |
| Message size (bytes) | 1024,1024 (1024,1024) |
| Throughput | 9808.62 trans/s (9983.06 trans/s, -1.75%) |
| Latency p50 | 94 µs (91 µs, +3.30%) |
| Latency p90 | 120 µs (118 µs, +1.69%) |
| Latency p99 | 226 µs (241 µs, -6.22%) |
| Latency mean | 101.78 µs (100.00 µs, +1.78%) |
| Latency max | 6074 µs (3043 µs, +99.61%) |
| Retransmissions | 0 (not measured) |

Cells: value in this run (previous run, change). Rows without a number show the test settings.

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.138 -l 60 -t TCP_CRR -- -k THROUGHPUT,THROUGHPUT_UNITS,MIN_LATENCY,MEAN_LATENCY,P50_LATENCY,P90_LATENCY,P99_LATENCY,MAX_LATENCY,STDDEV_LATENCY,LOCAL_TRANSPORT_RETRANS -r 1024,1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED TCP Connect/Request/Response TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.138 () port 42424 AF_INET : demo
THROUGHPUT=9808.62
THROUGHPUT_UNITS=Trans/s
MIN_LATENCY=68
MEAN_LATENCY=101.78
P50_LATENCY=94
P90_LATENCY=120
P99_LATENCY=226
MAX_LATENCY=6074
STDDEV_LATENCY=57.19
LOCAL_TRANSPORT_RETRANS=0
```

</details>

9808.62 transactions/s with a new TCP connection per transaction, p50 94 µs and p99 226 µs, within about 6% of the previous run. Test length changed from 10 s to 60 s, so the runs are not strictly like-for-like; the message size is the same. The maximum rose to 6074 µs; a longer test has more chances to catch a rare outlier.

### netperf TCP_RR

Result: PASS | Duration: 1m03s

**network summary**

| Metric | Value |
|---|---|
| Test length | 60 s (10 s) |
| Message size (bytes) | 1024,1024 (1024,1024) |
| Throughput | 38627.90 trans/s (40729.65 trans/s, -5.16%) |
| Latency p50 | 23 µs (22 µs, +4.55%) |
| Latency p90 | 30 µs (28 µs, +7.14%) |
| Latency p99 | 51 µs (49 µs, +4.08%) |
| Latency mean | 25.81 µs (24.48 µs, +5.43%) |
| Latency max | 50617 µs (2969 µs, +1604.85%) |
| Retransmissions | 0 (0) |

Cells: value in this run (previous run, change). Rows without a number show the test settings.

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.140 -l 60 -t TCP_RR -- -k THROUGHPUT,THROUGHPUT_UNITS,MIN_LATENCY,MEAN_LATENCY,P50_LATENCY,P90_LATENCY,P99_LATENCY,MAX_LATENCY,STDDEV_LATENCY,LOCAL_TRANSPORT_RETRANS -r 1024,1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED TCP REQUEST/RESPONSE TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.140 () port 42424 AF_INET : demo : first burst 0
THROUGHPUT=38627.90
THROUGHPUT_UNITS=Trans/s
MIN_LATENCY=15
MEAN_LATENCY=25.81
P50_LATENCY=23
P90_LATENCY=30
P99_LATENCY=51
MAX_LATENCY=50617
STDDEV_LATENCY=46.44
LOCAL_TRANSPORT_RETRANS=0
```

</details>

38627.90 transactions/s, p50 23 µs, p99 51 µs, 0 retransmissions: within about 7% of the previous run. Test length changed from 10 s to 60 s, so the runs are not strictly like-for-like; the message size is the same. **The maximum was 50617 µs (50.62 ms)**: at least one transaction stalled for about 2000 times the median. The p99 is unchanged, so the stall is rare. It could be the node VM being descheduled by the host for a moment, or other load on the node; this data cannot tell.

### netperf UDP_STREAM

Result: PASS | Duration: 1m03s

**network summary**

| Metric | Value |
|---|---|
| Test length | 60 s (10 s) |
| Message size (bytes) | 1024 (1024) |
| Throughput | 868.79 Mbit/s (926.32 Mbit/s, -6.21%) |
| Send calls/s | 106894 (114468, -6.62%) |
| Receive calls/s | 106053 (113078, -6.21%) |

Cells: value in this run (previous run, change). Rows without a number show the test settings.

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.142 -l 60 -t UDP_STREAM -- -k THROUGHPUT,THROUGHPUT_UNITS,LOCAL_SEND_CALLS,REMOTE_RECV_CALLS,LOCAL_TRANSPORT_RETRANS -m 1024 -R 1 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED UDP STREAM TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.142 () port 42424 AF_INET : demo
THROUGHPUT=868.79
THROUGHPUT_UNITS=10^6bits/s
LOCAL_SEND_CALLS=6413615
REMOTE_RECV_CALLS=6363188
LOCAL_TRANSPORT_RETRANS=-1
```

</details>

868.79 Mbit/s with 1024-byte datagrams, 6.21% lower than in the previous run. The receiver got 106053 of 106894 sends per second, so about 0.79% of the datagrams were lost. Test length changed from 10 s to 60 s, so the runs are not strictly like-for-like; the message size is the same.

### netperf UDP_RR

Result: PASS | Duration: 1m03s

**network summary**

| Metric | Value |
|---|---|
| Test length | 60 s (10 s) |
| Message size (bytes) | 1024,1024 (1024,1024) |
| Throughput | 42468.41 trans/s (41497.64 trans/s, +2.34%) |
| Latency p50 | 21 µs (22 µs, -4.55%) |
| Latency p90 | 27 µs (27 µs, 0.00%) |
| Latency p99 | 46 µs (47 µs, -2.13%) |
| Latency mean | 23.47 µs (24.02 µs, -2.29%) |
| Latency max | 13977 µs (3252 µs, +329.80%) |

Cells: value in this run (previous run, change). Rows without a number show the test settings.

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.144 -l 60 -t UDP_RR -- -k THROUGHPUT,THROUGHPUT_UNITS,MIN_LATENCY,MEAN_LATENCY,P50_LATENCY,P90_LATENCY,P99_LATENCY,MAX_LATENCY,STDDEV_LATENCY,LOCAL_TRANSPORT_RETRANS -r 1024,1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED UDP REQUEST/RESPONSE TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.144 () port 42424 AF_INET : demo : first burst 0
THROUGHPUT=42468.41
THROUGHPUT_UNITS=Trans/s
MIN_LATENCY=14
MEAN_LATENCY=23.47
P50_LATENCY=21
P90_LATENCY=27
P99_LATENCY=46
MAX_LATENCY=13977
STDDEV_LATENCY=30.74
LOCAL_TRANSPORT_RETRANS=-1
```

</details>

42468.41 transactions/s, p50 21 µs, p99 46 µs, about the same as in the previous run. The maximum was 13977 µs, another rare stall. Test length changed from 10 s to 60 s, so the runs are not strictly like-for-like; the message size is the same.

### iperf3 TCP_STREAM

Result: PASS | Duration: 11s

**network summary**

| Metric | Value |
|---|---|
| Protocol / streams | TCP / 4 (TCP / 1) |
| Message size (bytes) | 65507 (1024) |
| Duration | 10 s (10 s) |
| Throughput sent | 68041.84 Mbit/s (1024.69 Mbit/s, +6540.25%) |
| Throughput received | 68041.37 Mbit/s (1024.68 Mbit/s, +6540.28%) |
| Retransmissions | 8186 (3, +272766.67%) |
| CPU, client | 369.74% (96.84%, +281.81%) |
| CPU, server | 247.46% (61.22%, +304.21%) |

Cells: value in this run (previous run, change). Rows without a number show the test settings.

Command on isim-dev2: `iperf3 -s -D -p 22865`

Command on isim-dev2: `iperf3 -4 -P 4 -c 10.52.0.146 -t 10 -l 65507 -p 22865 -J`

<details><summary>stdout</summary>

```json
{
  "start": {
    "connected": [
      {
        "socket": 4,
        "local_host": "10.52.0.147",
        "local_port": 40332,
        "remote_host": "10.52.0.146",
        "remote_port": 22865
      },
      {
        "socket": 6,
        "local_host": "10.52.0.147",
        "local_port": 40346,
        "remote_host": "10.52.0.146",
        "remote_port": 22865
      },
      {
        "socket": 8,
        "local_host": "10.52.0.147",
        "local_port": 40362,
        "remote_host": "10.52.0.146",
        "remote_port": 22865
      },
      {
        "socket": 10,
        "local_host": "10.52.0.147",
        "local_port": 40364,
        "remote_host": "10.52.0.146",
        "remote_port": 22865
      }
    ],
    "version": "iperf 3.22",
    "system_info": "Linux network-benchmark-20261203151535-qcc7m-z8nz7 6.12.0-160000.40-default #1 SMP PREEMPT_DYNAMIC Thu Oct 22 09:10:19 UTC 2026 (3fd31e5) x86_64",
    "timestamp": {
      "time": "Thu, 03 Dec 2026 22:20:57 GMT",
      "timesecs": 1796336457,
      "timemillisecs": 1796336457272
    },
    "connecting_to": {
      "host": "10.52.0.146",
      "port": 22865
    },
    "cookie": "kijrivguxbbd4vbr4zhjgkwsjiotopi2jq55",
    "tcp_mss_default": 1398,
    "target_bitrate": 0,
    "fq_rate": 0,
    "sock_bufsize": 0,
    "sndbuf_actual": 16384,
    "rcvbuf_actual": 131072,
    "test_start": {
      "protocol": "TCP",
      "num_streams": 4,
      "blksize": 65507,
      "omit": 0,
      "duration": 10,
      "bytes": 0,
      "blocks": 0,
      "reverse": 0,
      "tos": 0,
      "target_bitrate": 0,
      "bidir": 0,
      "fqrate": 0,
      "interval": 1,
      "gso": 0,
      "gro": 0
    }
  },
  "intervals": [
    {
      "streams": [
        {
          "socket": 4,
          "start": 0,
          "end": 1.000701,
          "seconds": 1.0007009506225586,
          "bytes": 1996718867,
          "bits_per_second": 15962561968.250725,
          "retransmits": 1138,
          "snd_cwnd": 1210668,
          "snd_wnd": 5528448,
          "rtt": 75,
          "rttvar": 69,
          "pmtu": 1450,
          "reorder": 1,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 0,
          "end": 1.000901,
          "seconds": 1.0009009838104248,
          "bytes": 2076768421,
          "bits_per_second": 16599191764.95364,
          "retransmits": 292,
          "snd_cwnd": 1158942,
          "snd_wnd": 5472256,
          "rtt": 55,
          "rttvar": 25,
          "pmtu": 1450,
          "reorder": 4,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 0,
          "end": 1.004581,
          "seconds": 1.0045809745788574,
          "bytes": 1851489848,
          "bits_per_second": 14744375176.13698,
          "retransmits": 628,
          "snd_cwnd": 3620820,
          "snd_wnd": 2891136,
          "rtt": 39,
          "rttvar": 9,
          "pmtu": 1450,
          "reorder": 6,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 0,
          "end": 1.004843,
          "seconds": 1.00484299659729,
          "bytes": 2228875675,
          "bits_per_second": 17745066105.233665,
          "retransmits": 138,
          "snd_cwnd": 2779224,
          "snd_wnd": 5528576,
          "rtt": 527,
          "rttvar": 847,
          "pmtu": 1450,
          "reorder": 7,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 0,
        "end": 1.000701,
        "seconds": 1.0007009506225586,
        "bytes": 8153852811,
        "bits_per_second": 65185130929.89313,
        "retransmits": 2196,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 1.000701,
          "end": 2.000051,
          "seconds": 0.9993500113487244,
          "bytes": 2236277966,
          "bits_per_second": 17901859733.66361,
          "retransmits": 357,
          "snd_cwnd": 1210668,
          "snd_wnd": 5528576,
          "rtt": 37,
          "rttvar": 10,
          "pmtu": 1450,
          "reorder": 12,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 1.000901,
          "end": 2.001503,
          "seconds": 1.0006020069122314,
          "bytes": 2108473809,
          "bits_per_second": 16857642054.958992,
          "retransmits": 278,
          "snd_cwnd": 1160340,
          "snd_wnd": 5528576,
          "rtt": 31,
          "rttvar": 5,
          "pmtu": 1450,
          "reorder": 5,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 1.004581,
          "end": 2.002232,
          "seconds": 0.997650980949402,
          "bytes": 2108080767,
          "bits_per_second": 16904354787.433752,
          "retransmits": 1601,
          "snd_cwnd": 3623616,
          "snd_wnd": 5528576,
          "rtt": 48,
          "rttvar": 1,
          "pmtu": 1450,
          "reorder": 29,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 1.004843,
          "end": 2.002233,
          "seconds": 0.9973899722099304,
          "bytes": 2102447165,
          "bits_per_second": 16863591763.142189,
          "retransmits": 0,
          "snd_cwnd": 2784816,
          "snd_wnd": 5528576,
          "rtt": 37,
          "rttvar": 7,
          "pmtu": 1450,
          "reorder": 7,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 1.000701,
        "end": 2.000051,
        "seconds": 0.9993500113487244,
        "bytes": 8555279707,
        "bits_per_second": 68486753268.38717,
        "retransmits": 2236,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 2.000051,
          "end": 3.000577,
          "seconds": 1.000525951385498,
          "bytes": 2228613647,
          "bits_per_second": 17819536965.84388,
          "retransmits": 758,
          "snd_cwnd": 1212066,
          "snd_wnd": 5528576,
          "rtt": 35,
          "rttvar": 9,
          "pmtu": 1450,
          "reorder": 21,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 2.001503,
          "end": 3.012466,
          "seconds": 1.010962963104248,
          "bytes": 2111618145,
          "bits_per_second": 16709756713.667107,
          "retransmits": 0,
          "snd_cwnd": 1161738,
          "snd_wnd": 5528576,
          "rtt": 30,
          "rttvar": 4,
          "pmtu": 1450,
          "reorder": 14,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 2.002232,
          "end": 3.01525,
          "seconds": 1.013018012046814,
          "bytes": 2297723532,
          "bits_per_second": 18145569019.902615,
          "retransmits": 460,
          "snd_cwnd": 3623616,
          "snd_wnd": 5528576,
          "rtt": 31,
          "rttvar": 7,
          "pmtu": 1450,
          "reorder": 34,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 2.002233,
          "end": 3.017463,
          "seconds": 1.0152299404144287,
          "bytes": 2119151450,
          "bits_per_second": 16698888522.81041,
          "retransmits": 0,
          "snd_cwnd": 2787612,
          "snd_wnd": 5356928,
          "rtt": 47,
          "rttvar": 21,
          "pmtu": 1450,
          "reorder": 8,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 2.000051,
        "end": 3.000577,
        "seconds": 1.000525951385498,
        "bytes": 8757106774,
        "bits_per_second": 70020027061.75426,
        "retransmits": 1218,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 3.000577,
          "end": 4.000842,
          "seconds": 1.0002650022506714,
          "bytes": 2021677034,
          "bits_per_second": 16169131415.783417,
          "retransmits": 475,
          "snd_cwnd": 1212066,
          "snd_wnd": 5528576,
          "rtt": 34,
          "rttvar": 11,
          "pmtu": 1450,
          "reorder": 32,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 3.012466,
          "end": 4.004483,
          "seconds": 0.9920169711112976,
          "bytes": 2204114029,
          "bits_per_second": 17774809046.106236,
          "retransmits": 46,
          "snd_cwnd": 1161738,
          "snd_wnd": 5528576,
          "rtt": 36,
          "rttvar": 6,
          "pmtu": 1450,
          "reorder": 21,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 3.01525,
          "end": 4.020983,
          "seconds": 1.0057330131530762,
          "bytes": 2275189124,
          "bits_per_second": 18097758305.592842,
          "retransmits": 276,
          "snd_cwnd": 3623616,
          "snd_wnd": 5528576,
          "rtt": 48,
          "rttvar": 25,
          "pmtu": 1450,
          "reorder": 37,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 3.017463,
          "end": 4.046046,
          "seconds": 1.02858304977417,
          "bytes": 2183610338,
          "bits_per_second": 16983444076.621107,
          "retransmits": 0,
          "snd_cwnd": 2797398,
          "snd_wnd": 5528576,
          "rtt": 47,
          "rttvar": 23,
          "pmtu": 1450,
          "reorder": 11,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 3.000577,
        "end": 4.000842,
        "seconds": 1.0002650022506714,
        "bytes": 8684590525,
        "bits_per_second": 69458317589.51093,
        "retransmits": 797,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 4.000842,
          "end": 5.000479,
          "seconds": 0.999637007713318,
          "bytes": 2233002616,
          "bits_per_second": 17870507784.48486,
          "retransmits": 0,
          "snd_cwnd": 1213464,
          "snd_wnd": 5528576,
          "rtt": 34,
          "rttvar": 6,
          "pmtu": 1450,
          "reorder": 42,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 4.004483,
          "end": 5.006098,
          "seconds": 1.001615047454834,
          "bytes": 2017550093,
          "bits_per_second": 16114375263.244856,
          "retransmits": 648,
          "snd_cwnd": 1219056,
          "snd_wnd": 5528576,
          "rtt": 28,
          "rttvar": 5,
          "pmtu": 1450,
          "reorder": 33,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 4.020983,
          "end": 5.009071,
          "seconds": 0.9880880117416382,
          "bytes": 2160944916,
          "bits_per_second": 17495971130.677265,
          "retransmits": 0,
          "snd_cwnd": 3623616,
          "snd_wnd": 5528576,
          "rtt": 41,
          "rttvar": 3,
          "pmtu": 1450,
          "reorder": 40,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 4.046046,
          "end": 5.009095,
          "seconds": 0.9630489945411682,
          "bytes": 2196580724,
          "bits_per_second": 18246886598.300488,
          "retransmits": 1,
          "snd_cwnd": 2821164,
          "snd_wnd": 5528576,
          "rtt": 33,
          "rttvar": 6,
          "pmtu": 1450,
          "reorder": 23,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 4.000842,
        "end": 5.000479,
        "seconds": 0.999637007713318,
        "bytes": 8608078349,
        "bits_per_second": 68889633197.48305,
        "retransmits": 649,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 5.000479,
          "end": 6.001498,
          "seconds": 1.00101900100708,
          "bytes": 2137951959,
          "bits_per_second": 17086204812.089304,
          "retransmits": 178,
          "snd_cwnd": 1213464,
          "snd_wnd": 5299584,
          "rtt": 40,
          "rttvar": 9,
          "pmtu": 1450,
          "reorder": 54,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 5.006098,
          "end": 6.008467,
          "seconds": 1.0023690462112427,
          "bytes": 2002090441,
          "bits_per_second": 15978868849.292639,
          "retransmits": 0,
          "snd_cwnd": 1304334,
          "snd_wnd": 5528576,
          "rtt": 29,
          "rttvar": 4,
          "pmtu": 1450,
          "reorder": 45,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 5.009071,
          "end": 6.013266,
          "seconds": 1.004194974899292,
          "bytes": 1927019419,
          "bits_per_second": 15351755124.592258,
          "retransmits": 0,
          "snd_cwnd": 3623616,
          "snd_wnd": 5527808,
          "rtt": 32,
          "rttvar": 3,
          "pmtu": 1450,
          "reorder": 53,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 5.009095,
          "end": 6.014399,
          "seconds": 1.005303978919983,
          "bytes": 2141882379,
          "bits_per_second": 17044654543.602343,
          "retransmits": 0,
          "snd_cwnd": 2844930,
          "snd_wnd": 5528576,
          "rtt": 32,
          "rttvar": 6,
          "pmtu": 1450,
          "reorder": 28,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 5.000479,
        "end": 6.001498,
        "seconds": 1.00101900100708,
        "bytes": 8208944198,
        "bits_per_second": 65604702326.26035,
        "retransmits": 178,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 6.001498,
          "end": 7.000987,
          "seconds": 0.9994890093803406,
          "bytes": 2275123617,
          "bits_per_second": 18210294225.530483,
          "retransmits": 0,
          "snd_cwnd": 1214862,
          "snd_wnd": 5528576,
          "rtt": 35,
          "rttvar": 3,
          "pmtu": 1450,
          "reorder": 58,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 6.008467,
          "end": 7.010468,
          "seconds": 1.0020010471343994,
          "bytes": 2229989294,
          "bits_per_second": 17804287134.249985,
          "retransmits": 237,
          "snd_cwnd": 1360254,
          "snd_wnd": 5528576,
          "rtt": 39,
          "rttvar": 6,
          "pmtu": 1450,
          "reorder": 48,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 6.013266,
          "end": 7.020651,
          "seconds": 1.007385015487671,
          "bytes": 2282067359,
          "bits_per_second": 18122702433.847584,
          "retransmits": 0,
          "snd_cwnd": 3623616,
          "snd_wnd": 5527936,
          "rtt": 36,
          "rttvar": 10,
          "pmtu": 1450,
          "reorder": 56,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 6.014399,
          "end": 7.026548,
          "seconds": 1.0121489763259888,
          "bytes": 2218001513,
          "bits_per_second": 17531028059.13927,
          "retransmits": 0,
          "snd_cwnd": 2847726,
          "snd_wnd": 5528576,
          "rtt": 35,
          "rttvar": 10,
          "pmtu": 1450,
          "reorder": 29,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 6.001498,
        "end": 7.000987,
        "seconds": 0.9994890093803406,
        "bytes": 9005181783,
        "bits_per_second": 72078285591.81856,
        "retransmits": 237,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 7.000987,
          "end": 8.000824,
          "seconds": 0.9998369812965393,
          "bytes": 2071462354,
          "bits_per_second": 16574400769.324053,
          "retransmits": 0,
          "snd_cwnd": 1214862,
          "snd_wnd": 5528576,
          "rtt": 29,
          "rttvar": 7,
          "pmtu": 1450,
          "reorder": 59,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 7.010468,
          "end": 8.0068,
          "seconds": 0.9963319897651672,
          "bytes": 2125243601,
          "bits_per_second": 17064541721.687881,
          "retransmits": 0,
          "snd_cwnd": 1360254,
          "snd_wnd": 5528576,
          "rtt": 33,
          "rttvar": 14,
          "pmtu": 1450,
          "reorder": 52,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 7.020651,
          "end": 8.009014,
          "seconds": 0.988363027572632,
          "bytes": 2242632145,
          "bits_per_second": 18152294915.424248,
          "retransmits": 0,
          "snd_cwnd": 3623616,
          "snd_wnd": 5528576,
          "rtt": 33,
          "rttvar": 7,
          "pmtu": 1450,
          "reorder": 62,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 7.026548,
          "end": 8.010727,
          "seconds": 0.9841790199279785,
          "bytes": 2124588531,
          "bits_per_second": 17269935554.248867,
          "retransmits": 215,
          "snd_cwnd": 2850522,
          "snd_wnd": 5527936,
          "rtt": 47,
          "rttvar": 16,
          "pmtu": 1450,
          "reorder": 31,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 7.000987,
        "end": 8.000824,
        "seconds": 0.9998369812965393,
        "bytes": 8563926631,
        "bits_per_second": 68522583510.7217,
        "retransmits": 215,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 8.000824,
          "end": 9.00102,
          "seconds": 1.0001959800720215,
          "bytes": 2132252850,
          "bits_per_second": 17054680422.502495,
          "retransmits": 0,
          "snd_cwnd": 1216260,
          "snd_wnd": 5528576,
          "rtt": 35,
          "rttvar": 17,
          "pmtu": 1450,
          "reorder": 68,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 8.0068,
          "end": 9.002618,
          "seconds": 0.995818018913269,
          "bytes": 1754539488,
          "bits_per_second": 14095262023.193512,
          "retransmits": 0,
          "snd_cwnd": 1361652,
          "snd_wnd": 5528576,
          "rtt": 37,
          "rttvar": 1,
          "pmtu": 1450,
          "reorder": 61,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 8.009014,
          "end": 9.003463,
          "seconds": 0.994449019432068,
          "bytes": 1974774022,
          "bits_per_second": 15886377146.836933,
          "retransmits": 0,
          "snd_cwnd": 3623616,
          "snd_wnd": 5527936,
          "rtt": 37,
          "rttvar": 16,
          "pmtu": 1450,
          "reorder": 69,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 8.010727,
          "end": 9.004831,
          "seconds": 0.994104027748108,
          "bytes": 2099957899,
          "bits_per_second": 16899301001.782885,
          "retransmits": 0,
          "snd_cwnd": 2850522,
          "snd_wnd": 5528576,
          "rtt": 58,
          "rttvar": 37,
          "pmtu": 1450,
          "reorder": 35,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 8.000824,
        "end": 9.00102,
        "seconds": 1.0001959800720215,
        "bytes": 7961524259,
        "bits_per_second": 63679714117.04104,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 9.00102,
          "end": 10.001481,
          "seconds": 1.0004609823226929,
          "bytes": 2017681107,
          "bits_per_second": 16134011361.968006,
          "retransmits": 135,
          "snd_cwnd": 1219056,
          "snd_wnd": 5528576,
          "rtt": 126,
          "rttvar": 142,
          "pmtu": 1450,
          "reorder": 89,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 9.002618,
          "end": 10.001484,
          "seconds": 0.9988660216331482,
          "bytes": 2082991586,
          "bits_per_second": 16682850679.768276,
          "retransmits": 239,
          "snd_cwnd": 1363050,
          "snd_wnd": 5528576,
          "rtt": 34,
          "rttvar": 5,
          "pmtu": 1450,
          "reorder": 64,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 9.003463,
          "end": 10.001485,
          "seconds": 0.9980220198631287,
          "bytes": 2020890950,
          "bits_per_second": 16199169234.980608,
          "retransmits": 86,
          "snd_cwnd": 3623616,
          "snd_wnd": 5528576,
          "rtt": 47,
          "rttvar": 22,
          "pmtu": 1450,
          "reorder": 91,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 9.004831,
          "end": 10.001486,
          "seconds": 0.996654987335205,
          "bytes": 2044211442,
          "bits_per_second": 16408578438.688694,
          "retransmits": 0,
          "snd_cwnd": 2850522,
          "snd_wnd": 5528576,
          "rtt": 34,
          "rttvar": 17,
          "pmtu": 1450,
          "reorder": 39,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 9.00102,
        "end": 10.001481,
        "seconds": 1.0004609823226929,
        "bytes": 8165775085,
        "bits_per_second": 65296100332.006165,
        "retransmits": 460,
        "omitted": false,
        "sender": true
      }
    }
  ],
  "end": {
    "streams": [
      {
        "sender": {
          "socket": 4,
          "start": 0,
          "end": 10.001481,
          "seconds": 10.001481,
          "bytes": 21434676484,
          "bits_per_second": 17145201982.786348,
          "retransmits": 3041,
          "reorder": 89,
          "max_snd_cwnd": 1219056,
          "max_snd_wnd": 5528576,
          "max_rtt": 126,
          "min_rtt": 29,
          "mean_rtt": 48,
          "sender": true
        },
        "receiver": {
          "socket": 4,
          "start": 0,
          "end": 10.001558,
          "seconds": 10.001481,
          "bytes": 21434741991,
          "bits_per_second": 17145122382.73277,
          "sender": true
        }
      },
      {
        "sender": {
          "socket": 6,
          "start": 0,
          "end": 10.001481,
          "seconds": 10.001481,
          "bytes": 20808953620,
          "bits_per_second": 16644697816.253412,
          "retransmits": 1740,
          "reorder": 64,
          "max_snd_cwnd": 1363050,
          "max_snd_wnd": 5528576,
          "max_rtt": 55,
          "min_rtt": 28,
          "mean_rtt": 35,
          "sender": true
        },
        "receiver": {
          "socket": 6,
          "start": 0,
          "end": 10.001558,
          "seconds": 10.001481,
          "bytes": 20808953620,
          "bits_per_second": 16644569672.0451,
          "sender": true
        }
      },
      {
        "sender": {
          "socket": 8,
          "start": 0,
          "end": 10.001481,
          "seconds": 10.001481,
          "bytes": 21227543350,
          "bits_per_second": 16979520013.086061,
          "retransmits": 3051,
          "reorder": 91,
          "max_snd_cwnd": 3623616,
          "max_snd_wnd": 5528576,
          "max_rtt": 48,
          "min_rtt": 31,
          "mean_rtt": 39,
          "sender": true
        },
        "receiver": {
          "socket": 8,
          "start": 0,
          "end": 10.001558,
          "seconds": 10.001481,
          "bytes": 21227543350,
          "bits_per_second": 16979389291.14844,
          "sender": true
        }
      },
      {
        "sender": {
          "socket": 10,
          "start": 0,
          "end": 10.001481,
          "seconds": 10.001481,
          "bytes": 21593727480,
          "bits_per_second": 17272423938.01478,
          "retransmits": 354,
          "reorder": 39,
          "max_snd_cwnd": 2850522,
          "max_snd_wnd": 5528576,
          "max_rtt": 527,
          "min_rtt": 32,
          "mean_rtt": 89,
          "sender": true
        },
        "receiver": {
          "socket": 10,
          "start": 0,
          "end": 10.001558,
          "seconds": 10.001481,
          "bytes": 21593727480,
          "bits_per_second": 17272290961.068268,
          "sender": true
        }
      }
    ],
    "sum_sent": {
      "start": 0,
      "end": 10.001481,
      "seconds": 10.001481,
      "bytes": 85064900934,
      "bits_per_second": 68041843750.1406,
      "retransmits": 8186,
      "sender": true
    },
    "sum_received": {
      "start": 0,
      "end": 10.001558,
      "seconds": 10.001558,
      "bytes": 85064966441,
      "bits_per_second": 68041372306.994576,
      "sender": true
    },
    "cpu_utilization_percent": {
      "host_total": 369.7356802089961,
      "host_user": 2.109695955847342,
      "host_system": 367.6259942456933,
      "remote_total": 247.45827837122246,
      "remote_user": 7.788283999329307,
      "remote_system": 239.66999437189318
    },
    "sender_tcp_congestion": "cubic",
    "receiver_tcp_congestion": "cubic"
  }
}
```

</details>

With 4 streams and 65507-byte writes, TCP reaches 68041.84 Mbit/s, and the client uses 369.74% CPU (about 3.7 cores). The previous run's 1024.69 Mbit/s with 1 stream and 1024-byte writes was set by the cost per write, not by the network path. The settings differ, so the +6540.25% change is not growth. 8186 retransmissions in 10 s is high for traffic on one node; it points to buffers on the pod network path that overflow at this rate.

### iperf3 UDP_STREAM

Result: PASS | Duration: 11s

**network summary**

| Metric | Value |
|---|---|
| Protocol / streams | UDP / 4 (UDP / 1) |
| Message size (bytes) | 65507 (1024) |
| Duration | 10 s (10 s) |
| Throughput sent | 22224.33 Mbit/s (1343.08 Mbit/s, +1554.73%) |
| Throughput received | 21705.00 Mbit/s (1333.23 Mbit/s, +1528.00%) |
| Datagrams lost | 2.34% (0.72%, +223.89%) |
| Jitter | 0.022 ms (0.004 ms, +458.02%) |
| CPU, client | 383.01% (98.76%, +287.80%) |
| CPU, server | 66.70% (37.57%, +77.55%) |

Cells: value in this run (previous run, change). Rows without a number show the test settings.

Command on isim-dev2: `iperf3 -s -D -p 22865`

Command on isim-dev2: `iperf3 -4 -P 4 -c 10.52.0.148 -t 10 -l 65507 -p 22865 -J -u -b 0`

<details><summary>stdout</summary>

```json
{
  "start": {
    "connected": [
      {
        "socket": 4,
        "local_host": "10.52.0.149",
        "local_port": 53962,
        "remote_host": "10.52.0.148",
        "remote_port": 22865
      },
      {
        "socket": 6,
        "local_host": "10.52.0.149",
        "local_port": 34197,
        "remote_host": "10.52.0.148",
        "remote_port": 22865
      },
      {
        "socket": 8,
        "local_host": "10.52.0.149",
        "local_port": 41994,
        "remote_host": "10.52.0.148",
        "remote_port": 22865
      },
      {
        "socket": 10,
        "local_host": "10.52.0.149",
        "local_port": 41136,
        "remote_host": "10.52.0.148",
        "remote_port": 22865
      }
    ],
    "version": "iperf 3.22",
    "system_info": "Linux network-benchmark-20261203151535-kgthw-5scls 6.12.0-160000.40-default #1 SMP PREEMPT_DYNAMIC Thu Oct 22 09:10:19 UTC 2026 (3fd31e5) x86_64",
    "timestamp": {
      "time": "Thu, 03 Dec 2026 22:21:08 GMT",
      "timesecs": 1796336468,
      "timemillisecs": 1796336468865
    },
    "connecting_to": {
      "host": "10.52.0.148",
      "port": 22865
    },
    "cookie": "ytkje3sb72ptzrey5uzje6wzfgtwhulzig7g",
    "target_bitrate": 0,
    "fq_rate": 0,
    "sock_bufsize": 0,
    "sndbuf_actual": 212992,
    "rcvbuf_actual": 212992,
    "test_start": {
      "protocol": "UDP",
      "num_streams": 4,
      "blksize": 65507,
      "omit": 0,
      "duration": 10,
      "bytes": 0,
      "blocks": 0,
      "reverse": 0,
      "tos": 0,
      "target_bitrate": 0,
      "bidir": 0,
      "fqrate": 0,
      "interval": 1,
      "gso": 0,
      "gro": 0
    }
  },
  "intervals": [
    {
      "streams": [
        {
          "socket": 4,
          "start": 0,
          "end": 1.000873,
          "seconds": 1.0008729696273804,
          "bytes": 668629949,
          "bits_per_second": 5344374115.71962,
          "packets": 10208,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 0,
          "end": 1.000876,
          "seconds": 1.0008759498596191,
          "bytes": 670267624,
          "bits_per_second": 5357448136.057303,
          "packets": 10233,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 0,
          "end": 1.000884,
          "seconds": 1.0008840560913086,
          "bytes": 674067030,
          "bits_per_second": 5387773146.331397,
          "packets": 10291,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 0,
          "end": 1.000884,
          "seconds": 1.0008840560913086,
          "bytes": 648126258,
          "bits_per_second": 5180430273.0615,
          "packets": 9895,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 0,
        "end": 1.000873,
        "seconds": 1.0008729696273804,
        "bytes": 2661090861,
        "bits_per_second": 21270158685.498,
        "packets": 40627,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 1.000873,
          "end": 2.00052,
          "seconds": 0.99964702129364,
          "bytes": 733416372,
          "bits_per_second": 5869402750.189867,
          "packets": 11196,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 1.000876,
          "end": 2.000522,
          "seconds": 0.999646008014679,
          "bytes": 745273139,
          "bits_per_second": 5964296425.132576,
          "packets": 11377,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 1.000884,
          "end": 2.000522,
          "seconds": 0.999638020992279,
          "bytes": 742259817,
          "bits_per_second": 5940228774.11729,
          "packets": 11331,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 1.000884,
          "end": 2.000576,
          "seconds": 0.9996920228004456,
          "bytes": 719528888,
          "bits_per_second": 5758004438.081862,
          "packets": 10984,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 1.000873,
        "end": 2.00052,
        "seconds": 0.99964702129364,
        "bytes": 2940478216,
        "bits_per_second": 23532132069.535793,
        "packets": 44888,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 2.00052,
          "end": 3.000883,
          "seconds": 1.0003629922866821,
          "bytes": 730796092,
          "bits_per_second": 5844247319.30163,
          "packets": 11156,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 2.000522,
          "end": 3.000884,
          "seconds": 1.0003620386123657,
          "bytes": 735250568,
          "bits_per_second": 5879875801.92379,
          "packets": 11224,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 2.000522,
          "end": 3.000885,
          "seconds": 1.0003629922866821,
          "bytes": 728372333,
          "bits_per_second": 5824864283.19423,
          "packets": 11119,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 2.000576,
          "end": 3.000885,
          "seconds": 1.0003089904785156,
          "bytes": 732302753,
          "bits_per_second": 5856612386.536203,
          "packets": 11179,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 2.00052,
        "end": 3.000883,
        "seconds": 1.0003629922866821,
        "bytes": 2926721746,
        "bits_per_second": 23405278032.606514,
        "packets": 44678,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 3.000883,
          "end": 4.000866,
          "seconds": 0.999983012676239,
          "bytes": 723524815,
          "bits_per_second": 5788296847.672576,
          "packets": 11045,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 3.000884,
          "end": 4.000868,
          "seconds": 0.9999840259552002,
          "bytes": 710816457,
          "bits_per_second": 5686622494.362485,
          "packets": 10851,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 3.000885,
          "end": 4.000868,
          "seconds": 0.999983012676239,
          "bytes": 711864569,
          "bits_per_second": 5695013295.034666,
          "packets": 10867,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 3.000885,
          "end": 4.000869,
          "seconds": 0.9999840259552002,
          "bytes": 716057017,
          "bits_per_second": 5728547644.076704,
          "packets": 10931,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 3.000883,
        "end": 4.000866,
        "seconds": 0.999983012676239,
        "bytes": 2862262858,
        "bits_per_second": 22898491848.09466,
        "packets": 43694,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 4.000866,
          "end": 5.001041,
          "seconds": 1.0001749992370605,
          "bytes": 656380140,
          "bits_per_second": 5250122352.593822,
          "packets": 10020,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 4.000868,
          "end": 5.001042,
          "seconds": 1.0001740455627441,
          "bytes": 598340938,
          "bits_per_second": 4785894540.2915,
          "packets": 9134,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 4.000868,
          "end": 5.001043,
          "seconds": 1.0001749992370605,
          "bytes": 627426046,
          "bits_per_second": 5018530129.05625,
          "packets": 9578,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 4.000869,
          "end": 5.001043,
          "seconds": 1.0001740455627441,
          "bytes": 694046665,
          "bits_per_second": 5551407122.22339,
          "packets": 10595,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 4.000866,
        "end": 5.001041,
        "seconds": 1.0001749992370605,
        "bytes": 2576193789,
        "bits_per_second": 20605944287.47078,
        "packets": 39327,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 5.001041,
          "end": 6.001028,
          "seconds": 0.999987006187439,
          "bytes": 718022227,
          "bits_per_second": 5744252455.739713,
          "packets": 10961,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 5.001042,
          "end": 6.00103,
          "seconds": 0.9999880194664,
          "bytes": 708654726,
          "bits_per_second": 5669305729.307777,
          "packets": 10818,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 5.001043,
          "end": 6.001031,
          "seconds": 0.9999880194664,
          "bytes": 701907505,
          "bits_per_second": 5615327314.617567,
          "packets": 10715,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 5.001043,
          "end": 6.001031,
          "seconds": 0.9999880194664,
          "bytes": 697518536,
          "bits_per_second": 5580215141.955003,
          "packets": 10648,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 5.001041,
        "end": 6.001028,
        "seconds": 0.999987006187439,
        "bytes": 2826102994,
        "bits_per_second": 22609117730.637962,
        "packets": 43142,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 6.001028,
          "end": 7.00102,
          "seconds": 0.9999920129776,
          "bytes": 689723203,
          "bits_per_second": 5517829695.029373,
          "packets": 10529,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 6.00103,
          "end": 7.001022,
          "seconds": 0.9999920129776,
          "bytes": 696732452,
          "bits_per_second": 5573904134.89718,
          "packets": 10636,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 6.001031,
          "end": 7.001023,
          "seconds": 0.9999920129776,
          "bytes": 680421209,
          "bits_per_second": 5443413148.66275,
          "packets": 10387,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 6.001031,
          "end": 7.001023,
          "seconds": 0.9999920129776,
          "bytes": 674787607,
          "bits_per_second": 5398343972.694232,
          "packets": 10301,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 6.001028,
        "end": 7.00102,
        "seconds": 0.9999920129776,
        "bytes": 2741664471,
        "bits_per_second": 21933490951.283535,
        "packets": 41853,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 7.00102,
          "end": 8.001017,
          "seconds": 0.9999970197677612,
          "bytes": 718284255,
          "bits_per_second": 5746291165.282185,
          "packets": 10965,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 7.001022,
          "end": 8.001019,
          "seconds": 0.9999970197677612,
          "bytes": 703348659,
          "bits_per_second": 5626806041.188766,
          "packets": 10737,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 7.001023,
          "end": 8.00102,
          "seconds": 0.9999970197677612,
          "bytes": 703348659,
          "bits_per_second": 5626806041.188766,
          "packets": 10737,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 7.001023,
          "end": 8.00102,
          "seconds": 0.9999970197677612,
          "bytes": 705182855,
          "bits_per_second": 5641479652.919536,
          "packets": 10765,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 7.00102,
        "end": 8.001017,
        "seconds": 0.9999970197677612,
        "bytes": 2830164428,
        "bits_per_second": 22641382900.57925,
        "packets": 43204,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 8.001017,
          "end": 9.000855,
          "seconds": 0.9998379945755005,
          "bytes": 673346453,
          "bits_per_second": 5387644451.626438,
          "packets": 10279,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 8.001019,
          "end": 9.000857,
          "seconds": 0.9998379945755005,
          "bytes": 644261345,
          "bits_per_second": 5154925885.956418,
          "packets": 9835,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 8.00102,
          "end": 9.000858,
          "seconds": 0.9998379945755005,
          "bytes": 665747641,
          "bits_per_second": 5326844105.640577,
          "packets": 10163,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 8.00102,
          "end": 9.000859,
          "seconds": 0.9998390078544617,
          "bytes": 683893080,
          "bits_per_second": 5472025593.14068,
          "packets": 10440,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 8.001017,
        "end": 9.000855,
        "seconds": 0.9998379945755005,
        "bytes": 2667248519,
        "bits_per_second": 21341445581.950935,
        "packets": 40717,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 9.000855,
          "end": 10.001908,
          "seconds": 1.001052975654602,
          "bytes": 692146962,
          "bits_per_second": 5531351317.725384,
          "packets": 10566,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 6,
          "start": 9.000857,
          "end": 10.001909,
          "seconds": 1.0010520219802856,
          "bytes": 691491892,
          "bits_per_second": 5526121534.679787,
          "packets": 10555,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 8,
          "start": 9.000858,
          "end": 10.00191,
          "seconds": 1.0010520219802856,
          "bytes": 684089601,
          "bits_per_second": 5466965440.191457,
          "packets": 10442,
          "omitted": false,
          "sender": true
        },
        {
          "socket": 10,
          "start": 9.000859,
          "end": 10.001911,
          "seconds": 1.0010520219802856,
          "bytes": 686054811,
          "bits_per_second": 5482670598.020217,
          "packets": 10472,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 9.000855,
        "end": 10.001908,
        "seconds": 1.001052975654602,
        "bytes": 2753783266,
        "bits_per_second": 22007093194.63749,
        "packets": 42035,
        "omitted": false,
        "sender": true
      }
    }
  ],
  "end": {
    "streams": [
      {
        "udp": {
          "socket": 4,
          "start": 0,
          "end": 10.001908,
          "seconds": 10.001908,
          "bytes": 7004270468,
          "bits_per_second": 5602347446.507206,
          "jitter_ms": 0.026008410365754207,
          "lost_packets": 2497,
          "packets": 106925,
          "lost_percent": 2.335281739537059,
          "out_of_order": 0,
          "sender": true
        }
      },
      {
        "udp": {
          "socket": 6,
          "start": 0,
          "end": 10.001908,
          "seconds": 10.001908,
          "bytes": 6904437800,
          "bits_per_second": 5522496547.658707,
          "jitter_ms": 0.013400046869446148,
          "lost_packets": 1852,
          "packets": 105400,
          "lost_percent": 1.7571157495256167,
          "out_of_order": 0,
          "sender": true
        }
      },
      {
        "udp": {
          "socket": 8,
          "start": 0,
          "end": 10.001908,
          "seconds": 10.001908,
          "bytes": 6919504410,
          "bits_per_second": 5534547536.330068,
          "jitter_ms": 0.03217910750265535,
          "lost_packets": 2204,
          "packets": 105630,
          "lost_percent": 2.086528448357474,
          "out_of_order": 0,
          "sender": true
        }
      },
      {
        "udp": {
          "socket": 10,
          "start": 0,
          "end": 10.001908,
          "seconds": 10.001908,
          "bytes": 6957498470,
          "bits_per_second": 5564936986.0230665,
          "jitter_ms": 0.017511036352382527,
          "lost_packets": 3356,
          "packets": 106210,
          "lost_percent": 3.1597777987006874,
          "out_of_order": 0,
          "sender": true
        }
      }
    ],
    "sum": {
      "start": 0,
      "end": 10.001996,
      "seconds": 10.001996,
      "bytes": 27785711148,
      "bits_per_second": 22224328516.519047,
      "jitter_ms": 0.022274650272559558,
      "lost_packets": 9909,
      "packets": 424165,
      "lost_percent": 2.3361191988966556,
      "sender": true
    },
    "sum_sent": {
      "start": 0,
      "end": 10.001908,
      "seconds": 10.001908,
      "bytes": 27785711148,
      "bits_per_second": 22224328516.519047,
      "jitter_ms": 0,
      "lost_packets": 0,
      "packets": 424165,
      "lost_percent": 0,
      "sender": true
    },
    "sum_received": {
      "start": 0,
      "end": 10.001996,
      "seconds": 10.001996,
      "bytes": 27136667792,
      "bits_per_second": 21705001915.217724,
      "jitter_ms": 0.022274650272559558,
      "lost_packets": 9909,
      "packets": 424165,
      "lost_percent": 2.3361191988966556,
      "sender": false
    },
    "cpu_utilization_percent": {
      "host_total": 383.005382672617,
      "host_user": 0.9387273916107934,
      "host_system": 382.0666652742717,
      "remote_total": 66.69849356460124,
      "remote_user": 1.694677336242612,
      "remote_system": 65.00382622633704
    }
  }
}
```

</details>

<details><summary>stderr</summary>

```
warning: UDP block size 65507 exceeds TCP MSS 1398, may result in fragmentation / drops
```

</details>

With 4 streams and 65507-byte datagrams at unlimited rate, UDP sends 22224.33 Mbit/s and receives 21705.00 Mbit/s, with 2.34% loss and 0.022 ms jitter. The client used 383.01% CPU. Loss is expected when UDP is sent with no rate limit. The settings differ from the previous run, so the change is not growth.

**Caveat for capacity planning:** these rates use about 4 of the node's 11.01 allocatable cores, which is close to the 4.96 cores left for VMs. On this node, high VM network throughput competes directly with VM CPU.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run.
