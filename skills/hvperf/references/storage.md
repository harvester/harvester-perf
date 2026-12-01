# Storage

> **Maintainers:** this file ships inside the `hvperf` skill, and the agent uses
> it to interpret storage results.

## Understanding Kbench Results

Ref: <https://github.com/longhorn/kbench#understanding-the-result>

IOPS: IO operations per second. Higher is better. It's a measurement of how many
IO operations can the device handle in a second, mainly concerning the smaller IO
chunks, e.g. 4k.

Bandwidth: Also called Throughput. Higher is better. It's a measurement of how
many data can the device read/write in a second. It's mainly concering the bigger
IO chunks, e.g. 128k.

Latency: The total time each request spent in the IO path. Lower is better. It's
a measurement of how efficient is the storage system to handle each request. The
data path overhead of a storage system can be expressed as the latency it added
on top of the native storage system (SSD/NVMe).
