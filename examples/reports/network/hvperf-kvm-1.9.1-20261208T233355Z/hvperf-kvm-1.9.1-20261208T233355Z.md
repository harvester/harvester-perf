# hvperf report: kvm-1.9.1

| Cluster | Generated (UTC) | Run ID |
|---|---|---|
| kvm-1.9.1 | 2026-12-08T23:36:24Z | 20261208163355 |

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

All 7 cases passed. The cluster has one node, so client and server pods ran on the same node. These figures measure the pod network path inside one host (CNI, veth, kernel), not the physical network between nodes. They cannot say whether a multi-node cluster would meet Longhorn's 10 Gbps inter-node guidance. Same-node TCP throughput was about 1.1 Gbit/s with 1024-byte messages, limited by the client's CPU (iperf3 client at 98.18%). TCP_RR p99 latency was 55 µs.

| Suite | Result | Passed | Errored | Skipped | Total |
|---|---|---|---|---|---|
| network-benchmark | PASS | 7 | 0 | 0 | 7 |

## Failures

No errors.

## network-benchmark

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
NetPerfTestLengthSeconds=10
NetPerfTestStartWaitSeconds=2
```

</details>

### netperf TCP_STREAM

Result: PASS | Duration: 13s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024 |
| Throughput | 1096.47 Mbit/s |
| Send calls/s | 133849 |
| Receive calls/s | 112803 |
| Retransmissions | 4 |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.71 -l 10 -t TCP_STREAM -- -k THROUGHPUT,THROUGHPUT_UNITS,LOCAL_SEND_CALLS,REMOTE_RECV_CALLS,LOCAL_TRANSPORT_RETRANS -m 1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED TCP STREAM TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.71 () port 42424 AF_INET : demo
THROUGHPUT=1096.47
THROUGHPUT_UNITS=10^6bits/s
LOCAL_SEND_CALLS=1338489
REMOTE_RECV_CALLS=1128033
LOCAL_TRANSPORT_RETRANS=4
```

</details>

1096.47 Mbit/s with 1024-byte messages over 10 s, with 4 retransmissions. The traffic stayed on the same node, so this is the cost of the CNI path on the host, not a link speed. The small message size means many system calls per byte (133849 send calls/s), so the result is bound by CPU rather than the network. The iperf3 TCP case confirms this: its client ran at 98.18% CPU.

### netperf TCP_CRR

Result: PASS | Duration: 15s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024,1024 |
| Throughput | 9533.02 trans/s |
| Latency p50 | 96 µs |
| Latency p90 | 127 µs |
| Latency p99 | 238 µs |
| Latency mean | 104.69 µs |
| Latency max | 4973 µs |
| Retransmissions | 0 |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.73 -l 10 -t TCP_CRR -- -k THROUGHPUT,THROUGHPUT_UNITS,MIN_LATENCY,MEAN_LATENCY,P50_LATENCY,P90_LATENCY,P99_LATENCY,MAX_LATENCY,STDDEV_LATENCY,LOCAL_TRANSPORT_RETRANS -r 1024,1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED TCP Connect/Request/Response TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.73 () port 42424 AF_INET : demo
THROUGHPUT=9533.02
THROUGHPUT_UNITS=Trans/s
MIN_LATENCY=75
MEAN_LATENCY=104.69
P50_LATENCY=96
P90_LATENCY=127
P99_LATENCY=238
MAX_LATENCY=4973
STDDEV_LATENCY=56.99
LOCAL_TRANSPORT_RETRANS=0
```

</details>

9533.02 connections/s, each opening a TCP connection, exchanging 1024 bytes each way and closing it. p50 is 96 µs and p99 is 238 µs. This is about 4 times the TCP_RR latency, which is the cost of the TCP handshake and teardown. That matters for workloads without keepalive, such as HTTP/1.0-style services. The max of 4973 µs is a single outlier; p99 stays low.

### netperf TCP_RR

Result: PASS | Duration: 13s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024,1024 |
| Throughput | 39238.73 trans/s |
| Latency p50 | 23 µs |
| Latency p90 | 30 µs |
| Latency p99 | 55 µs |
| Latency mean | 25.40 µs |
| Latency max | 3348 µs |
| Retransmissions | 0 |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.75 -l 10 -t TCP_RR -- -k THROUGHPUT,THROUGHPUT_UNITS,MIN_LATENCY,MEAN_LATENCY,P50_LATENCY,P90_LATENCY,P99_LATENCY,MAX_LATENCY,STDDEV_LATENCY,LOCAL_TRANSPORT_RETRANS -r 1024,1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED TCP REQUEST/RESPONSE TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.75 () port 42424 AF_INET : demo : first burst 0
THROUGHPUT=39238.73
THROUGHPUT_UNITS=Trans/s
MIN_LATENCY=15
MEAN_LATENCY=25.40
P50_LATENCY=23
P90_LATENCY=30
P99_LATENCY=55
MAX_LATENCY=3348
STDDEV_LATENCY=27.19
LOCAL_TRANSPORT_RETRANS=0
```

</details>

39238.73 transactions/s on one persistent connection. p50 is 23 µs, p90 30 µs, p99 55 µs, with no retransmissions. This is the round-trip floor for pod-to-pod traffic on this node. No source gives a threshold, so this run is a baseline for later comparison.

### netperf UDP_STREAM

Result: PASS | Duration: 13s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024 |
| Throughput | 883.32 Mbit/s |
| Send calls/s | 108266 |
| Receive calls/s | 107828 |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.77 -l 10 -t UDP_STREAM -- -k THROUGHPUT,THROUGHPUT_UNITS,LOCAL_SEND_CALLS,REMOTE_RECV_CALLS,LOCAL_TRANSPORT_RETRANS -m 1024 -R 1 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED UDP STREAM TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.77 () port 42424 AF_INET : demo
THROUGHPUT=883.32
THROUGHPUT_UNITS=10^6bits/s
LOCAL_SEND_CALLS=1082661
REMOTE_RECV_CALLS=1078281
LOCAL_TRANSPORT_RETRANS=-1
```

</details>

883.32 Mbit/s sent with 1024-byte datagrams. Receive calls/s (107828) are within 0.4% of send calls/s (108266), so almost no datagrams were lost. UDP has no flow control, so this is the rate at which the sender can produce traffic.

### netperf UDP_RR

Result: PASS | Duration: 13s

**network summary**

| Metric | Value |
|---|---|
| Test length | 10 s |
| Message size (bytes) | 1024,1024 |
| Throughput | 41029.77 trans/s |
| Latency p50 | 22 µs |
| Latency p90 | 27 µs |
| Latency p99 | 52 µs |
| Latency mean | 24.30 µs |
| Latency max | 11677 µs |

Command on isim-dev2: `netserver -d -4`

Command on isim-dev2: `netperf -s 2 -H 10.52.0.79 -l 10 -t UDP_RR -- -k THROUGHPUT,THROUGHPUT_UNITS,MIN_LATENCY,MEAN_LATENCY,P50_LATENCY,P90_LATENCY,P99_LATENCY,MAX_LATENCY,STDDEV_LATENCY,LOCAL_TRANSPORT_RETRANS -r 1024,1024 -P 42424`

<details><summary>stdout</summary>

```
MIGRATED UDP REQUEST/RESPONSE TEST from 0.0.0.0 (0.0.0.0) port 42424 AF_INET to 10.52.0.79 () port 42424 AF_INET : demo : first burst 0
THROUGHPUT=41029.77
THROUGHPUT_UNITS=Trans/s
MIN_LATENCY=14
MEAN_LATENCY=24.30
P50_LATENCY=22
P90_LATENCY=27
P99_LATENCY=52
MAX_LATENCY=11677
STDDEV_LATENCY=54.33
LOCAL_TRANSPORT_RETRANS=-1
```

</details>

41029.77 transactions/s, with p50 22 µs and p99 52 µs, close to TCP_RR. The max of 11677 µs is a single stall; p99 is not affected. The test does not show lost datagrams directly, but a lost datagram would lower the transaction rate, and the rate here matches TCP_RR.

### iperf3 TCP_STREAM

Result: PASS | Duration: 11s

**network summary**

| Metric | Value |
|---|---|
| Protocol / streams | TCP / 1 |
| Message size (bytes) | 1024 |
| Duration | 10 s |
| Throughput sent | 1085.75 Mbit/s |
| Throughput received | 1085.61 Mbit/s |
| Retransmissions | 3 |
| CPU, client | 98.18% |
| CPU, server | 66.02% |

Command on isim-dev2: `iperf3 -s -D -p 22865`

Command on isim-dev2: `iperf3 -4 -P 1 -c 10.52.0.81 -t 10 -l 1024 -p 22865 -J`

<details><summary>stdout</summary>

```json
{
  "start": {
    "connected": [
      {
        "socket": 4,
        "local_host": "10.52.0.82",
        "local_port": 35332,
        "remote_host": "10.52.0.81",
        "remote_port": 22865
      }
    ],
    "version": "iperf 3.22",
    "system_info": "Linux network-benchmark-20261208163355-nxwxf-8b9m6 6.12.0-160000.40-default #1 SMP PREEMPT_DYNAMIC Thu Oct 22 09:10:19 UTC 2026 (3fd31e5) x86_64",
    "timestamp": {
      "time": "Tue, 08 Dec 2026 23:35:07 GMT",
      "timesecs": 1796772907,
      "timemillisecs": 1796772907244
    },
    "connecting_to": {
      "host": "10.52.0.81",
      "port": 22865
    },
    "cookie": "nrwqdwhjmjtsfzczhpzo2n3e4oyysqtspa6v",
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
          "end": 1.001078,
          "seconds": 1.0010780096054077,
          "bytes": 146406400,
          "bits_per_second": 1169989939.6068735,
          "retransmits": 1,
          "snd_cwnd": 167760,
          "snd_wnd": 3710336,
          "rtt": 21,
          "rttvar": 4,
          "pmtu": 1450,
          "reorder": 36,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 0,
        "end": 1.001078,
        "seconds": 1.0010780096054077,
        "bytes": 146406400,
        "bits_per_second": 1169989939.6068735,
        "retransmits": 1,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 1.001078,
          "end": 2.001043,
          "seconds": 0.999965012073517,
          "bytes": 149014528,
          "bits_per_second": 1192157935.1341908,
          "retransmits": 0,
          "snd_cwnd": 184536,
          "snd_wnd": 3710336,
          "rtt": 23,
          "rttvar": 6,
          "pmtu": 1450,
          "reorder": 82,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 1.001078,
        "end": 2.001043,
        "seconds": 0.999965012073517,
        "bytes": 149014528,
        "bits_per_second": 1192157935.1341908,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 2.001043,
          "end": 3.00103,
          "seconds": 0.999987006187439,
          "bytes": 136189952,
          "bits_per_second": 1089533773.1976278,
          "retransmits": 0,
          "snd_cwnd": 184536,
          "snd_wnd": 3710336,
          "rtt": 35,
          "rttvar": 10,
          "pmtu": 1450,
          "reorder": 114,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 2.001043,
        "end": 3.00103,
        "seconds": 0.999987006187439,
        "bytes": 136189952,
        "bits_per_second": 1089533773.1976278,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 3.00103,
          "end": 4.000582,
          "seconds": 0.999552011489868,
          "bytes": 119905280,
          "bits_per_second": 959672162.102115,
          "retransmits": 1,
          "snd_cwnd": 184536,
          "snd_wnd": 3710336,
          "rtt": 28,
          "rttvar": 5,
          "pmtu": 1450,
          "reorder": 156,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 3.00103,
        "end": 4.000582,
        "seconds": 0.999552011489868,
        "bytes": 119905280,
        "bits_per_second": 959672162.102115,
        "retransmits": 1,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 4.000582,
          "end": 5.000991,
          "seconds": 1.0004090070724487,
          "bytes": 131151872,
          "bits_per_second": 1048786015.1023378,
          "retransmits": 1,
          "snd_cwnd": 211098,
          "snd_wnd": 3709696,
          "rtt": 23,
          "rttvar": 3,
          "pmtu": 1450,
          "reorder": 215,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 4.000582,
        "end": 5.000991,
        "seconds": 1.0004090070724487,
        "bytes": 131151872,
        "bits_per_second": 1048786015.1023378,
        "retransmits": 1,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 5.000991,
          "end": 6.001041,
          "seconds": 1.0000499486923218,
          "bytes": 132544512,
          "bits_per_second": 1060303135.2449298,
          "retransmits": 0,
          "snd_cwnd": 216690,
          "snd_wnd": 3710976,
          "rtt": 23,
          "rttvar": 1,
          "pmtu": 1450,
          "reorder": 267,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 5.000991,
        "end": 6.001041,
        "seconds": 1.0000499486923218,
        "bytes": 132544512,
        "bits_per_second": 1060303135.2449298,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 6.001041,
          "end": 7.001031,
          "seconds": 0.9999899864196777,
          "bytes": 137420800,
          "bits_per_second": 1099377408.7039866,
          "retransmits": 0,
          "snd_cwnd": 230670,
          "snd_wnd": 3710976,
          "rtt": 22,
          "rttvar": 1,
          "pmtu": 1450,
          "reorder": 331,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 6.001041,
        "end": 7.001031,
        "seconds": 0.9999899864196777,
        "bytes": 137420800,
        "bits_per_second": 1099377408.7039866,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 7.001031,
          "end": 8.001056,
          "seconds": 1.0000250339508057,
          "bytes": 135513088,
          "bits_per_second": 1084077565.2555618,
          "retransmits": 0,
          "snd_cwnd": 230670,
          "snd_wnd": 3710976,
          "rtt": 22,
          "rttvar": 6,
          "pmtu": 1450,
          "reorder": 388,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 7.001031,
        "end": 8.001056,
        "seconds": 1.0000250339508057,
        "bytes": 135513088,
        "bits_per_second": 1084077565.2555618,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 8.001056,
          "end": 9.001048,
          "seconds": 0.9999920129776,
          "bytes": 132385792,
          "bits_per_second": 1059094795.0138514,
          "retransmits": 0,
          "snd_cwnd": 230670,
          "snd_wnd": 3710976,
          "rtt": 18,
          "rttvar": 2,
          "pmtu": 1450,
          "reorder": 429,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 8.001056,
        "end": 9.001048,
        "seconds": 0.9999920129776,
        "bytes": 132385792,
        "bits_per_second": 1059094795.0138514,
        "retransmits": 0,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 9.001048,
          "end": 10.001762,
          "seconds": 1.0007139444351196,
          "bytes": 136095744,
          "bits_per_second": 1087989188.173633,
          "retransmits": 0,
          "snd_cwnd": 388644,
          "snd_wnd": 3710976,
          "rtt": 23,
          "rttvar": 5,
          "pmtu": 1450,
          "reorder": 477,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 9.001048,
        "end": 10.001762,
        "seconds": 1.0007139444351196,
        "bytes": 136095744,
        "bits_per_second": 1087989188.173633,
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
          "end": 10.001762,
          "seconds": 10.001762,
          "bytes": 1357425664,
          "bits_per_second": 1085749222.1870508,
          "retransmits": 3,
          "reorder": 477,
          "max_snd_cwnd": 388644,
          "max_snd_wnd": 3710976,
          "max_rtt": 35,
          "min_rtt": 18,
          "mean_rtt": 23,
          "sender": true
        },
        "receiver": {
          "socket": 4,
          "start": 0,
          "end": 10.003005,
          "seconds": 10.001762,
          "bytes": 1357425664,
          "bits_per_second": 1085614304.1016176,
          "sender": true
        }
      }
    ],
    "sum_sent": {
      "start": 0,
      "end": 10.001762,
      "seconds": 10.001762,
      "bytes": 1357425664,
      "bits_per_second": 1085749222.1870508,
      "retransmits": 3,
      "sender": true
    },
    "sum_received": {
      "start": 0,
      "end": 10.003005,
      "seconds": 10.003005,
      "bytes": 1357425664,
      "bits_per_second": 1085614304.1016176,
      "sender": true
    },
    "cpu_utilization_percent": {
      "host_total": 98.18216491258546,
      "host_user": 1.6725897870725086,
      "host_system": 96.50957512551295,
      "remote_total": 66.02484088314876,
      "remote_user": 2.1595565181975935,
      "remote_system": 63.86529436192608
    },
    "sender_tcp_congestion": "cubic",
    "receiver_tcp_congestion": "cubic"
  }
}
```

</details>

1085.75 Mbit/s sent and 1085.61 Mbit/s received on 1 stream, with 3 retransmissions. This agrees with netperf TCP_STREAM (1096.47 Mbit/s). The client CPU was at 98.18%, so a single stream with 1024-byte messages saturates one core. More streams or a larger message size would show more headroom.

### iperf3 UDP_STREAM

Result: PASS | Duration: 11s

**network summary**

| Metric | Value |
|---|---|
| Protocol / streams | UDP / 1 |
| Message size (bytes) | 1024 |
| Duration | 10 s |
| Throughput sent | 1197.03 Mbit/s |
| Throughput received | 1185.10 Mbit/s |
| Datagrams lost | 1.00% |
| Jitter | 0.004 ms |
| CPU, client | 97.63% |
| CPU, server | 36.18% |

Command on isim-dev2: `iperf3 -s -D -p 22865`

Command on isim-dev2: `iperf3 -4 -P 1 -c 10.52.0.83 -t 10 -l 1024 -p 22865 -J -u -b 0`

<details><summary>stdout</summary>

```json
{
  "start": {
    "connected": [
      {
        "socket": 4,
        "local_host": "10.52.0.84",
        "local_port": 35326,
        "remote_host": "10.52.0.83",
        "remote_port": 22865
      }
    ],
    "version": "iperf 3.22",
    "system_info": "Linux network-benchmark-20261208163355-g89hc-xf6sp 6.12.0-160000.40-default #1 SMP PREEMPT_DYNAMIC Thu Oct 22 09:10:19 UTC 2026 (3fd31e5) x86_64",
    "timestamp": {
      "time": "Tue, 08 Dec 2026 23:35:19 GMT",
      "timesecs": 1796772919,
      "timemillisecs": 1796772919010
    },
    "connecting_to": {
      "host": "10.52.0.83",
      "port": 22865
    },
    "cookie": "n32kfpstjprbupjinbmflnmtgzkiudtku3ur",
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
          "end": 1.00024,
          "seconds": 1.0002399682998657,
          "bytes": 139735040,
          "bits_per_second": 1117612128.51761,
          "packets": 136461,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 0,
        "end": 1.00024,
        "seconds": 1.0002399682998657,
        "bytes": 139735040,
        "bits_per_second": 1117612128.51761,
        "packets": 136461,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 1.00024,
          "end": 2.001035,
          "seconds": 1.0007950067520142,
          "bytes": 141451264,
          "bits_per_second": 1130711188.9701908,
          "packets": 138136,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 1.00024,
        "end": 2.001035,
        "seconds": 1.0007950067520142,
        "bytes": 141451264,
        "bits_per_second": 1130711188.9701908,
        "packets": 138136,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 2.001035,
          "end": 3.001051,
          "seconds": 1.0000159740448,
          "bytes": 135353344,
          "bits_per_second": 1082809455.1532538,
          "packets": 132182,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 2.001035,
        "end": 3.001051,
        "seconds": 1.0000159740448,
        "bytes": 135353344,
        "bits_per_second": 1082809455.1532538,
        "packets": 132182,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 3.001051,
          "end": 4.001054,
          "seconds": 1.0000029802322388,
          "bytes": 140878848,
          "bits_per_second": 1127027425.1965334,
          "packets": 137577,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 3.001051,
        "end": 4.001054,
        "seconds": 1.0000029802322388,
        "bytes": 140878848,
        "bits_per_second": 1127027425.1965334,
        "packets": 137577,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 4.001054,
          "end": 5.000208,
          "seconds": 0.999153971672058,
          "bytes": 146353152,
          "bits_per_second": 1171816606.043866,
          "packets": 142923,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 4.001054,
        "end": 5.000208,
        "seconds": 0.999153971672058,
        "bytes": 146353152,
        "bits_per_second": 1171816606.043866,
        "packets": 142923,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 5.000208,
          "end": 6.000198,
          "seconds": 0.9999899864196777,
          "bytes": 148927488,
          "bits_per_second": 1191431834.4983733,
          "packets": 145438,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 5.000208,
        "end": 6.000198,
        "seconds": 0.9999899864196777,
        "bytes": 148927488,
        "bits_per_second": 1191431834.4983733,
        "packets": 145438,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 6.000198,
          "end": 7.001203,
          "seconds": 1.0010050535202026,
          "bytes": 140237824,
          "bits_per_second": 1120776151.98309,
          "packets": 136951,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 6.000198,
        "end": 7.001203,
        "seconds": 1.0010050535202026,
        "bytes": 140237824,
        "bits_per_second": 1120776151.98309,
        "packets": 136951,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 7.001203,
          "end": 8.001212,
          "seconds": 1.0000089406967163,
          "bytes": 157210624,
          "bits_per_second": 1257673747.5204554,
          "packets": 153526,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 7.001203,
        "end": 8.001212,
        "seconds": 1.0000089406967163,
        "bytes": 157210624,
        "bits_per_second": 1257673747.5204554,
        "packets": 153526,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 8.001212,
          "end": 9.001045,
          "seconds": 0.9998329877853394,
          "bytes": 172572672,
          "bits_per_second": 1380811988.468224,
          "packets": 168528,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 8.001212,
        "end": 9.001045,
        "seconds": 0.9998329877853394,
        "bytes": 172572672,
        "bits_per_second": 1380811988.468224,
        "packets": 168528,
        "omitted": false,
        "sender": true
      }
    },
    {
      "streams": [
        {
          "socket": 4,
          "start": 9.001045,
          "end": 10.001509,
          "seconds": 1.0004639625549316,
          "bytes": 173793280,
          "bits_per_second": 1389701470.555129,
          "packets": 169720,
          "omitted": false,
          "sender": true
        }
      ],
      "sum": {
        "start": 9.001045,
        "end": 10.001509,
        "seconds": 1.0004639625549316,
        "bytes": 173793280,
        "bits_per_second": 1389701470.555129,
        "packets": 169720,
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
          "bytes": 1496515584,
          "bits_per_second": 1197031835.0960839,
          "jitter_ms": 0.003917958818047258,
          "lost_packets": 14550,
          "packets": 1461442,
          "lost_percent": 0.9955920248631146,
          "out_of_order": 0,
          "sender": true
        }
      }
    ],
    "sum": {
      "start": 0,
      "end": 10.001612,
      "seconds": 10.001612,
      "bytes": 1496515584,
      "bits_per_second": 1197031835.0960839,
      "jitter_ms": 0.003917958818047258,
      "lost_packets": 14550,
      "packets": 1461442,
      "lost_percent": 0.9955920248631146,
      "sender": true
    },
    "sum_sent": {
      "start": 0,
      "end": 10.001509,
      "seconds": 10.001509,
      "bytes": 1496515584,
      "bits_per_second": 1197031835.0960839,
      "jitter_ms": 0,
      "lost_packets": 0,
      "packets": 1461442,
      "lost_percent": 0,
      "sender": true
    },
    "sum_received": {
      "start": 0,
      "end": 10.001612,
      "seconds": 10.001612,
      "bytes": 1481616384,
      "bits_per_second": 1185102068.7465181,
      "jitter_ms": 0.003917958818047258,
      "lost_packets": 14550,
      "packets": 1461441,
      "lost_percent": 0.9955920248631146,
      "sender": false
    },
    "cpu_utilization_percent": {
      "host_total": 97.62975818144403,
      "host_user": 2.0027131140274474,
      "host_system": 95.6270550619426,
      "remote_total": 36.177199670975575,
      "remote_user": 4.7572165061321146,
      "remote_system": 31.419973166532174
    }
  }
}
```

</details>

1197.03 Mbit/s sent and 1185.10 Mbit/s received, with 1.00% of datagrams lost and 0.004 ms of jitter. At a client CPU of 97.63%, this loss is consistent with the receiver's socket buffer overflowing on the same host, not with loss on a wire. Jitter is very low.

## Cluster health after the run

All healthy. After the run, every pod in the system namespaces was Running or Completed and fully Ready. No system pod restarted or was replaced during the run.
