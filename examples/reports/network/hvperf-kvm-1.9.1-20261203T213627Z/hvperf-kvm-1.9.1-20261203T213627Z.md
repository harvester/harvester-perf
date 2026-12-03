# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-03T21:39:11Z | 20261203143628 |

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

All 7 network cases passed. This is a single-node cluster, so every test measured pod-to-pod traffic on the same node, not traffic between nodes or through a NIC. With 1024-byte messages and one stream, bulk throughput is about 1–1.3 Gbit/s, and the iperf3 client used 97–99% CPU, so the sender's CPU is the limit, not the network. Request/response latency is low (p99 under 50 µs). These results do not show whether the cluster can carry inter-node or external VM traffic; that needs a multi-node cluster.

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
IPerfClientMessageSizeBytes=1024
IPerfClientParallelStreams=1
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
NetPerfTestLengthSeconds=10
```

</details>

### netperf TCP_STREAM

Result: PASS | Duration: 13s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024 |
| Throughput | 1116.76 Mbit/s |
| Send calls/s | 136325 |
| Receive calls/s | 115844 |
| Retransmissions | 3 |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.95 -l 10 -t TCP_STREAM -- -k THROUGHPUT,THROUGHPUT_UNITS,LOCAL_SEND_CALLS,REMOTE_RECV_CALLS,LOCAL_TRANSPORT_RETRANS -m 1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED TCP STREAM TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.95 () port 42424 AF_INET : demo
THROUGHPUT=1116.76
THROUGHPUT_UNITS=10^6bits/s
LOCAL_SEND_CALLS=1363253
REMOTE_RECV_CALLS=1158441
LOCAL_TRANSPORT_RETRANS=3
```

</details>

TCP bulk throughput is 1116.76 Mbit/s with 1024-byte sends, and 3 retransmissions in 10 s. Both pods run on `isim-dev2`, the only node, so the traffic stays on the node's pod network and never reaches a physical NIC. The small message size makes this test bound by system calls per second (136325 send calls/s), so the figure is not the link's maximum.

### netperf TCP_CRR

Result: PASS | Duration: 15s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024,1024 |
| Throughput | 9983.06 trans/s |
| Latency p50 | 91 µs |
| Latency p90 | 118 µs |
| Latency p99 | 241 µs |
| Latency mean | 100.00 µs |
| Latency max | 3043 µs |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.97 -l 10 -t TCP_CRR -- -k THROUGHPUT,THROUGHPUT_UNITS,MIN_LATENCY,MEAN_LATENCY,P50_LATENCY,P90_LATENCY,P99_LATENCY,MAX_LATENCY,STDDEV_LATENCY,LOCAL_TRANSPORT_RETRANS -r 1024,1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED TCP Connect/Request/Response TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.97 () port 42424 AF_INET : demo
THROUGHPUT=9983.06
THROUGHPUT_UNITS=Trans/s
MIN_LATENCY=68
MEAN_LATENCY=100.00
P50_LATENCY=91
P90_LATENCY=118
P99_LATENCY=241
MAX_LATENCY=3043
STDDEV_LATENCY=58.41
LOCAL_TRANSPORT_RETRANS=-1
```

</details>

Opening a new TCP connection for each 1024-byte request/response gives 9983.06 transactions/s, with p50 91 µs and p99 241 µs. This is about 4 times slower than TCP_RR, which is the cost of the TCP handshake and teardown per transaction. The 3043 µs maximum is a rare outlier.

### netperf TCP_RR

Result: PASS | Duration: 13s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024,1024 |
| Throughput | 40729.65 trans/s |
| Latency p50 | 22 µs |
| Latency p90 | 28 µs |
| Latency p99 | 49 µs |
| Latency mean | 24.48 µs |
| Latency max | 2969 µs |
| Retransmissions | 0 |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.99 -l 10 -t TCP_RR -- -k THROUGHPUT,THROUGHPUT_UNITS,MIN_LATENCY,MEAN_LATENCY,P50_LATENCY,P90_LATENCY,P99_LATENCY,MAX_LATENCY,STDDEV_LATENCY,LOCAL_TRANSPORT_RETRANS -r 1024,1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED TCP REQUEST/RESPONSE TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.99 () port 42424 AF_INET : demo : first burst 0
THROUGHPUT=40729.65
THROUGHPUT_UNITS=Trans/s
MIN_LATENCY=15
MEAN_LATENCY=24.48
P50_LATENCY=22
P90_LATENCY=28
P99_LATENCY=49
MAX_LATENCY=2969
STDDEV_LATENCY=22.57
LOCAL_TRANSPORT_RETRANS=0
```

</details>

On one persistent TCP connection, 1024-byte request/response gives 40729.65 transactions/s, with p50 22 µs, p99 49 µs and 0 retransmissions. Latency is low and steady; the 2969 µs maximum is a rare outlier.

### netperf UDP_STREAM

Result: PASS | Duration: 13s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024 |
| Throughput | 926.32 Mbit/s |
| Send calls/s | 114468 |
| Receive calls/s | 113078 |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.101 -l 10 -t UDP_STREAM -- -k THROUGHPUT,THROUGHPUT_UNITS,LOCAL_SEND_CALLS,REMOTE_RECV_CALLS,LOCAL_TRANSPORT_RETRANS -m 1024 -R 1 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED UDP STREAM TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.101 () port 42424 AF_INET : demo
THROUGHPUT=926.32
THROUGHPUT_UNITS=10^6bits/s
LOCAL_SEND_CALLS=1144679
REMOTE_RECV_CALLS=1130776
LOCAL_TRANSPORT_RETRANS=-1
```

</details>

UDP bulk throughput is 926.32 Mbit/s with 1024-byte datagrams. The receiver got 113078 of 114468 sends per second, so about 1.21% of the datagrams were lost.

### netperf UDP_RR

Result: PASS | Duration: 13s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024,1024 |
| Throughput | 41497.64 trans/s |
| Latency p50 | 22 µs |
| Latency p90 | 27 µs |
| Latency p99 | 47 µs |
| Latency mean | 24.02 µs |
| Latency max | 3252 µs |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.103 -l 10 -t UDP_RR -- -k THROUGHPUT,THROUGHPUT_UNITS,MIN_LATENCY,MEAN_LATENCY,P50_LATENCY,P90_LATENCY,P99_LATENCY,MAX_LATENCY,STDDEV_LATENCY,LOCAL_TRANSPORT_RETRANS -r 1024,1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED UDP REQUEST/RESPONSE TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.103 () port 42424 AF_INET : demo : first burst 0
THROUGHPUT=41497.64
THROUGHPUT_UNITS=Trans/s
MIN_LATENCY=14
MEAN_LATENCY=24.02
P50_LATENCY=22
P90_LATENCY=27
P99_LATENCY=47
MAX_LATENCY=3252
STDDEV_LATENCY=24.13
LOCAL_TRANSPORT_RETRANS=-1
```

</details>

UDP request/response matches TCP_RR: 41497.64 transactions/s, p50 22 µs, p99 47 µs.

### iperf3 TCP_STREAM

Result: PASS | Duration: 11s

**network summary**

| Metric | Value |
|---|---|
| Protocol / streams | TCP / 1 |
| Message size (bytes) | 1024 |
| Duration | 10 s |
| Throughput sent | 1024.69 Mbit/s |
| Throughput received | 1024.68 Mbit/s |
| Retransmissions | 3 |
| CPU, client | 96.84% |
| CPU, server | 61.22% |

Command on isim-dev2: `iperf3 -s -D -p 22865`

Command on isim-dev2: `iperf3 -4 -P 1 -c 10.52.0.105 -t 10 -l 1024 -p 22865 -J`

<details><summary>stdout</summary>

```json
{
  "start": {
    "connected": [
      {
        "socket": 4,
        "local_host": "10.52.0.106",
        "local_port": 52442,
        "remote_host": "10.52.0.105",
        "remote_port": 22865
      }
    ],
    "version": "iperf 3.22",
    "system_info": "Linux network-benchmark-20261203143628-fz6sf-8v4hg 6.12.0-160000.40-default #1 SMP PREEMPT_DYNAMIC Thu Oct 22 09:10:19 UTC 2026 (3fd31e5) x86_64",
    "timestamp": {
      "time": "Thu, 03 Dec 2026 21:37:39 GMT",
      "timesecs": 1796333859,
      "timemillisecs": 1796333859292
    },
    "connecting_to": {
      "host": "10.52.0.105",
      "port": 22865
    },
    "cookie": "oepfs5uuqnomzaux5axmspvhfcrvq2tu3jmi",
    "tcp_mss_default": 1398,
    "target_bitrate": 0,
    "fq_rate": 0,
    "sock_bufsize": 0,
    "sndbuf_actual": 16384,
    "rcvbuf_actual": 131072,
    "test_start": {
      "protocol": "TCP",
      "num_streams": 1,
      "blksize": 1024,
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
          "end": 1.001071,
          "seconds": 1.0010709762573242,
          "bytes": 127474688,
          "bits_per_second": 1018706493.5322449,
          "retransmits": 1,
          "snd_cwnd": 205506,
          "snd_wnd": 3710336,
          "rtt": 24,
          "rttvar": 4,
          "pmtu": 1450,
          "reorder": 41,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 0,
        "end": 1.001071,
        "seconds": 1.0010709762573242,
        "bytes": 127474688,
        "bits_per_second": 1018706493.5322449,
        "retransmits": 1,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 1.001071,
          "end": 2.000912,
          "seconds": 0.9998409748077393,
          "bytes": 127463424,
          "bits_per_second": 1019869576.9555563,
          "retransmits": 1,
          "snd_cwnd": 212496,
          "snd_wnd": 3703808,
          "rtt": 30,
          "rttvar": 5,
          "pmtu": 1450,
          "reorder": 86,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 1.001071,
        "end": 2.000912,
        "seconds": 0.9998409748077393,
        "bytes": 127463424,
        "bits_per_second": 1019869576.9555563,
        "retransmits": 1,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 2.000912,
          "end": 3.000942,
          "seconds": 1.0000300407409668,
          "bytes": 135646208,
          "bits_per_second": 1085137065.6784966,
          "retransmits": 1,
          "snd_cwnd": 232068,
          "snd_wnd": 3710336,
          "rtt": 28,
          "rttvar": 7,
          "pmtu": 1450,
          "reorder": 138,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 2.000912,
        "end": 3.000942,
        "seconds": 1.0000300407409668,
        "bytes": 135646208,
        "bits_per_second": 1085137065.6784966,
        "retransmits": 1,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 3.000942,
          "end": 4.000077,
          "seconds": 0.9991350173950195,
          "bytes": 113542144,
          "bits_per_second": 909123528.037531,
          "retransmits": 0,
          "snd_cwnd": 253038,
          "snd_wnd": 3710336,
          "rtt": 22,
          "rttvar": 6,
          "pmtu": 1450,
          "reorder": 213,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 3.000942,
        "end": 4.000077,
        "seconds": 0.9991350173950195,
        "bytes": 113542144,
        "bits_per_second": 909123528.037531,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 4.000077,
          "end": 5.001035,
          "seconds": 1.00095796585083,
          "bytes": 126808064,
          "bits_per_second": 1013493619.7222719,
          "retransmits": 0,
          "snd_cwnd": 262824,
          "snd_wnd": 3710336,
          "rtt": 26,
          "rttvar": 9,
          "pmtu": 1450,
          "reorder": 252,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 4.000077,
        "end": 5.001035,
        "seconds": 1.00095796585083,
        "bytes": 126808064,
        "bits_per_second": 1013493619.7222719,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 5.001035,
          "end": 6.001034,
          "seconds": 0.9999989867210388,
          "bytes": 127245312,
          "bits_per_second": 1017963527.4810257,
          "retransmits": 0,
          "snd_cwnd": 272610,
          "snd_wnd": 3710336,
          "rtt": 24,
          "rttvar": 2,
          "pmtu": 1450,
          "reorder": 292,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 5.001035,
        "end": 6.001034,
        "seconds": 0.9999989867210388,
        "bytes": 127245312,
        "bits_per_second": 1017963527.4810257,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 6.001034,
          "end": 7.001073,
          "seconds": 1.000038981437683,
          "bytes": 126113792,
          "bits_per_second": 1008871008.7576418,
          "retransmits": 0,
          "snd_cwnd": 286590,
          "snd_wnd": 3710336,
          "rtt": 25,
          "rttvar": 1,
          "pmtu": 1450,
          "reorder": 337,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 6.001034,
        "end": 7.001073,
        "seconds": 1.000038981437683,
        "bytes": 126113792,
        "bits_per_second": 1008871008.7576418,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 7.001073,
          "end": 8.001037,
          "seconds": 0.9999639987945557,
          "bytes": 123606016,
          "bits_per_second": 988883729.0062885,
          "retransmits": 0,
          "snd_cwnd": 294978,
          "snd_wnd": 3710336,
          "rtt": 71,
          "rttvar": 8,
          "pmtu": 1450,
          "reorder": 362,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 7.001073,
        "end": 8.001037,
        "seconds": 0.9999639987945557,
        "bytes": 123606016,
        "bits_per_second": 988883729.0062885,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 8.001037,
          "end": 9.001031,
          "seconds": 0.9999939799308777,
          "bytes": 130199552,
          "bits_per_second": 1041602686.5201708,
          "retransmits": 0,
          "snd_cwnd": 325734,
          "snd_wnd": 3710336,
          "rtt": 24,
          "rttvar": 1,
          "pmtu": 1450,
          "reorder": 428,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 8.001037,
        "end": 9.001031,
        "seconds": 0.9999939799308777,
        "bytes": 130199552,
        "bits_per_second": 1041602686.5201708,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 9.001031,
          "end": 10.001263,
          "seconds": 1.0002319812774658,
          "bytes": 141827072,
          "bits_per_second": 1134353427.2428505,
          "retransmits": 0,
          "snd_cwnd": 325734,
          "snd_wnd": 3710336,
          "rtt": 19,
          "rttvar": 4,
          "pmtu": 1450,
          "reorder": 484,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 9.001031,
        "end": 10.001263,
        "seconds": 1.0002319812774658,
        "bytes": 141827072,
        "bits_per_second": 1134353427.2428505,
        "retransmits": 0,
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
          "end": 10.001263,
          "seconds": 10.001263,
          "bytes": 1281020928,
          "bits_per_second": 1024687324.3909295,
          "retransmits": 3,
          "reorder": 484,
          "max_snd_cwnd": 325734,
          "max_snd_wnd": 3710336,
          "max_rtt": 71,
          "min_rtt": 19,
          "mean_rtt": 29,
          "sender": true
        },
        "receiver": {
          "socket": 4,
          "start": 0,
          "end": 10.001364,
          "seconds": 10.001263,
          "bytes": 1281020928,
          "bits_per_second": 1024676976.4604107,
          "sender": true
        }
      }
    ],
    "sum_sent": {
      "start": 0,
      "end": 10.001263,
      "seconds": 10.001263,
      "bytes": 1281020928,
      "bits_per_second": 1024687324.3909295,
      "retransmits": 3,
      "sender": true
    },
    "sum_received": {
      "start": 0,
      "end": 10.001364,
      "seconds": 10.001364,
      "bytes": 1281020928,
      "bits_per_second": 1024676976.4604107,
      "sender": true
    },
    "cpu_utilization_percent": {
      "host_total": 96.8380092976208,
      "host_user": 1.6590186022383455,
      "host_system": 95.17902068125913,
      "remote_total": 61.2199822745241,
      "remote_user": 1.8964599441039596,
      "remote_system": 59.323492334691544
    },
    "sender_tcp_congestion": "cubic",
    "receiver_tcp_congestion": "cubic"
  }
}
```

</details>

iperf3 TCP reaches 1024.69 Mbit/s with one stream and 1024-byte writes, and 3 retransmissions. Client CPU is 96.84%, so one sender core is saturated. Larger messages or more parallel streams (`IPerfClientMessageSizeBytes`, `IPerfClientParallelStreams`) would show more of the path's capacity.

### iperf3 UDP_STREAM

Result: PASS | Duration: 11s

**network summary**

| Metric | Value |
|---|---|
| Protocol / streams | UDP / 1 |
| Message size (bytes) | 1024 |
| Duration | 10 s |
| Throughput sent | 1343.08 Mbit/s |
| Throughput received | 1333.23 Mbit/s |
| Datagrams lost | 0.72% |
| Jitter | 0.004 ms |
| CPU, client | 98.76% |
| CPU, server | 37.57% |

Command on isim-dev2: `iperf3 -s -D -p 22865`

Command on isim-dev2: `iperf3 -4 -P 1 -c 10.52.0.107 -t 10 -l 1024 -p 22865 -J -u -b 0`

<details><summary>stdout</summary>

```json
{
  "start": {
    "connected": [
      {
        "socket": 4,
        "local_host": "10.52.0.108",
        "local_port": 34964,
        "remote_host": "10.52.0.107",
        "remote_port": 22865
      }
    ],
    "version": "iperf 3.22",
    "system_info": "Linux network-benchmark-20261203143628-lqwbv-rx9g5 6.12.0-160000.40-default #1 SMP PREEMPT_DYNAMIC Thu Oct 22 09:10:19 UTC 2026 (3fd31e5) x86_64",
    "timestamp": {
      "time": "Thu, 03 Dec 2026 21:37:50 GMT",
      "timesecs": 1796333870,
      "timemillisecs": 1796333870755
    },
    "connecting_to": {
      "host": "10.52.0.107",
      "port": 22865
    },
    "cookie": "rmu4jpcs44ipyggblrrrxw5ndbkzpoe7ldwf",
    "target_bitrate": 0,
    "fq_rate": 0,
    "sock_bufsize": 0,
    "sndbuf_actual": 212992,
    "rcvbuf_actual": 212992,
    "test_start": {
      "protocol": "UDP",
      "num_streams": 1,
      "blksize": 1024,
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
          "end": 1.00048,
          "seconds": 1.000480055809021,
          "bytes": 170585088,
          "bits_per_second": 1364025895.4452364,
          "packets": 166588,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 0,
        "end": 1.00048,
        "seconds": 1.000480055809021,
        "bytes": 170585088,
        "bits_per_second": 1364025895.4452364,
        "packets": 166588,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 1.00048,
          "end": 2.000898,
          "seconds": 1.000417947769165,
          "bytes": 173770752,
          "bits_per_second": 1389585241.9480631,
          "packets": 169698,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 1.00048,
        "end": 2.000898,
        "seconds": 1.000417947769165,
        "bytes": 173770752,
        "bits_per_second": 1389585241.9480631,
        "packets": 169698,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 2.000898,
          "end": 3.00077,
          "seconds": 0.9998720288276672,
          "bytes": 167031808,
          "bits_per_second": 1336425487.9364266,
          "packets": 163118,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 2.000898,
        "end": 3.00077,
        "seconds": 0.9998720288276672,
        "bytes": 167031808,
        "bits_per_second": 1336425487.9364266,
        "packets": 163118,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 3.00077,
          "end": 4.001023,
          "seconds": 1.0002529621124268,
          "bytes": 170255360,
          "bits_per_second": 1361698421.89071,
          "packets": 166266,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 3.00077,
        "end": 4.001023,
        "seconds": 1.0002529621124268,
        "bytes": 170255360,
        "bits_per_second": 1361698421.89071,
        "packets": 166266,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 4.001023,
          "end": 5.000028,
          "seconds": 0.9990050196647644,
          "bytes": 163353600,
          "bits_per_second": 1308130363.9880927,
          "packets": 159525,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 4.001023,
        "end": 5.000028,
        "seconds": 0.9990050196647644,
        "bytes": 163353600,
        "bits_per_second": 1308130363.9880927,
        "packets": 159525,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 5.000028,
          "end": 6.00077,
          "seconds": 1.000741958618164,
          "bytes": 163840000,
          "bits_per_second": 1309748221.0197892,
          "packets": 160001,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 5.000028,
        "end": 6.00077,
        "seconds": 1.000741958618164,
        "bytes": 163840000,
        "bits_per_second": 1309748221.0197892,
        "packets": 160001,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 6.00077,
          "end": 7.000783,
          "seconds": 1.000012993812561,
          "bytes": 158695424,
          "bits_per_second": 1269546895.7455993,
          "packets": 154976,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 6.00077,
        "end": 7.000783,
        "seconds": 1.000012993812561,
        "bytes": 158695424,
        "bits_per_second": 1269546895.7455993,
        "packets": 154976,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 7.000783,
          "end": 8.001024,
          "seconds": 1.0002410411834717,
          "bytes": 167435264,
          "bits_per_second": 1339159319.452782,
          "packets": 163512,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 7.000783,
        "end": 8.001024,
        "seconds": 1.0002410411834717,
        "bytes": 167435264,
        "bits_per_second": 1339159319.452782,
        "packets": 163512,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 8.001024,
          "end": 9.000779,
          "seconds": 0.999755024909973,
          "bytes": 171070464,
          "bits_per_second": 1368899058.170013,
          "packets": 167062,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 8.001024,
        "end": 9.000779,
        "seconds": 0.999755024909973,
        "bytes": 171070464,
        "bits_per_second": 1368899058.170013,
        "packets": 167062,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 9.000779,
          "end": 10.001509,
          "seconds": 1.000730037689209,
          "bytes": 173056000,
          "bits_per_second": 1383438038.091508,
          "packets": 169000,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 9.000779,
        "end": 10.001509,
        "seconds": 1.000730037689209,
        "bytes": 173056000,
        "bits_per_second": 1383438038.091508,
        "packets": 169000,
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
          "end": 10.001509,
          "seconds": 10.001509,
          "bytes": 1679098880,
          "bits_per_second": 1343076433.7661445,
          "jitter_ms": 0.00399172648700163,
          "lost_packets": 11827,
          "packets": 1639746,
          "lost_percent": 0.7212702455136344,
          "out_of_order": 0,
          "sender": true
        }
      }
    ],
    "sum": {
      "start": 0,
      "end": 10.002667,
      "seconds": 10.002667,
      "bytes": 1679098880,
      "bits_per_second": 1343076433.7661445,
      "jitter_ms": 0.00399172648700163,
      "lost_packets": 11827,
      "packets": 1639746,
      "lost_percent": 0.7212702455136344,
      "sender": true
    },
    "sum_sent": {
      "start": 0,
      "end": 10.001509,
      "seconds": 10.001509,
      "bytes": 1679098880,
      "bits_per_second": 1343076433.7661445,
      "jitter_ms": 0,
      "lost_packets": 0,
      "packets": 1639746,
      "lost_percent": 0,
      "sender": true
    },
    "sum_received": {
      "start": 0,
      "end": 10.002667,
      "seconds": 10.002667,
      "bytes": 1666988032,
      "bits_per_second": 1333234851.8650074,
      "jitter_ms": 0.00399172648700163,
      "lost_packets": 11827,
      "packets": 1639745,
      "lost_percent": 0.7212702455136344,
      "sender": false
    },
    "cpu_utilization_percent": {
      "host_total": 98.76373008541654,
      "host_user": 2.291137881672236,
      "host_system": 96.4725922037443,
      "remote_total": 37.56608847880805,
      "remote_user": 5.425801002110533,
      "remote_system": 32.14029747400924
    }
  }
}
```

</details>

iperf3 UDP, unlimited rate (`-b 0`), sends 1343.08 Mbit/s and receives 1333.23 Mbit/s, with 0.72% datagram loss and 0.004 ms jitter. Client CPU is 98.76%, so the sender is CPU-bound here too. A small loss is expected when UDP is sent with no rate limit.

## Cluster health after the run

All healthy. Every system pod is Running or Completed, and no system pod restarted or was replaced during the run.
