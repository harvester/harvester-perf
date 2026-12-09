# harvester-perf

[![build](https://github.com/harvester/harvester-perf/actions/workflows/build.yml/badge.svg)](https://github.com/harvester/harvester-perf/actions/workflows/build.yml)

This repository contains a collection of tools, pipelines and documentation for
assessing Harvester performance and benchmark results.

`hvperf` is a CLI for running performance, capacity and benchmark test suites
against [SUSE Harvester](https://harvesterhci.io) clusters.

## Table of contents

- [Requirements](#requirements)
- [Concept](#concept)
- [Supported suites](#supported-suites)
- [Quick start](#quick-start)
  - [Let an AI agent run it](#let-an-ai-agent-run-it)
- [Commands](#commands)
  - [Setting up the tools](#setting-up-the-tools)
  - [Configuration File For Parameters Overrides](#configuration-file-for-parameters-overrides)
- [Development](#development)
- [Release](#release)
- [License](#license)

## Requirements

- A kubeconfig with cluster-admin on the target Harvester cluster.
- Docker (or a compatible runtime) for running build and test targets.
- Go 1.26+ only if you build outside the container.
- The `rancher-monitoring` addon, only for the metrics cases; suites skip those
cases when it is not enabled.
- For `etcd-benchmark`'s metrics cases, the RKE2 server config
  [`etcd-expose-metrics`](https://docs.rke2.io/reference/server_config#database)
  must be set to `true`; etcd does not expose metrics otherwise.
- For the `storage-kbench` suite, the pod requires 4 CPUs to effectively run the
  benchmark. If the cluster has fewer than 4 CPUs available, the pod will not start.

## Concept

Suites are driven from your workstation using an ordinary kubeconfig. Nothing is
installed on the Harvester nodes; suites that need on-node access (such as the
etcd benchmark) schedule a short-lived helper job in the test namespace, which
is deleted once the run is over unless `--keep-alive` is set.

These helper pods run **privileged**, since the on-node access they need can't
be had otherwise: e.g., the etcd benchmark's job pod mounts `/var/lib/rancher` to
reach the RKE2 etcd TLS certs, and `node-capacity`'s daemonset pod uses `hostPID`
to run `nsenter`/`lsblk` against the node's disks.

Every command that talks to a cluster accepts the standard kubectl connection
flags (`--kubeconfig`, `--context`, `--namespace`, `--server`, `--as`, …), so
targeting a specific cluster works the same way it does with `kubectl`:

```bash
hvperf run node-capacity --kubeconfig ~/.kube/harvester.yaml --context prod
```

Suites that create resources put them in the `harvester-perf-system` namespace,
creating the namespace if it does not exist. Pass `--namespace` to use a
different one.

## Supported suites

| Suite | Description | External tools |
| --- | --- | --- |
| `node-capacity` | Per-node OS and disk info. | `lsblk` (`registry.suse.com/bci/bci-base` container image) |
| `system-footprint` | Per-namespace CPU/memory usage and requests, host memory, node allocatable (Prometheus). | `rancher-monitoring` addon |
| `etcd-benchmark` | Benchmarks the cluster's etcd from a job pod. | `etcdctl`, `benchmark` (tools directory) |
| `network-benchmark` | netperf and iperf3 throughput and latency between pods. | `netperf`, `netserver`, `iperf3` (tools directory) |
| `storage-kbench` | Bandwidth, IOPS and latency of a fresh Longhorn PVC. | `longhornio/kbench` container image |
| `vm-density` | Creates VMIs until the compute-density limit; records boot latency. | none |

Tools in the tools directory come from `hvperf tool install`; see
[Setting up the tools](#setting-up-the-tools). Run `hvperf list` for each
suite's requirements and whether it is exclusive.

## Quick start

```bash
# client and cluster versions
hvperf version

hvperf tool install --tool-source ./dist/hvperf-tools-<version>.tar.gz

# what can be run
hvperf list

# run a single suite
hvperf run node-capacity

# run several suites (one comma-separated argument, not a space-separated list)
hvperf run node-capacity,system-footprint

# run exclusive suites one at a time because they stress the cluster and may
# temporarily degrade its performance
hvperf run storage-kbench
hvperf run etcd-benchmark
hvperf run network-benchmark
```

### Let an AI agent run it

The `hvperf` skill teaches an AI agent to run benchmarks in a fixed
**plan → validate → execute → report** flow:

1. **Plan:** pick suites for your workload, and show you the order, duration and
   unmet requirements. The agent waits for your confirmation; it never starts
   `hvperf run` on its own.
2. **Validate:** check system pods and each suite's requirements before every
   run. It stops if the cluster is unhealthy.
3. **Execute:** run exclusive suites one at a time, and non-exclusive suites
   together in one run. It saves the JSON results and re-checks cluster health
   after each run.
4. **Report:** render the results into a markdown report, with failures first
   and a plain-language reading of each result.

`hvperf` alone prints raw results (`text`, `json` or `yaml`). It does not write
a markdown report or interpret the numbers. Use the agent for that.

The skill is the `skills/hvperf/` directory in this repository, or
`hvperf-<version>/skills/hvperf/` after extracting the release archive. Copy it
to where your agent looks for skills (paths below are relative to the repository
or the extracted `hvperf-<version>/` directory):

```bash
# Claude Code: for all your projects, or for one project
cp -r skills/hvperf ~/.claude/skills/
cp -r skills/hvperf <project>/.claude/skills/

# GitHub Copilot (CLI, IDE agent mode): for all your projects, or for one repository
cp -r skills/hvperf ~/.copilot/skills/
cp -r skills/hvperf <repo>/.github/skills/
```

The skill also needs `kubectl` and Python 3.8+ on the machine where the agent
runs. Then ask the agent, for example:

> Check whether my Harvester cluster has enough storage and network performance
> for a database workload, and write me a report.

The agent saves `hvperf-<cluster>-<timestamp>.json` (raw results) and
`hvperf-<cluster>-<timestamp>.md` (the report) in a timestamped folder,
`hvperf-<cluster>-<timestamp>/`, under the current directory.

## Commands

| Command | Description |
| --- | --- |
| `hvperf list` | List registered suites. `-o` accepts `table` (default), `name`, `json`, `yaml`. |
| `hvperf run <suite>[,<suite>...]` | Run the named suites, given as a single comma-separated argument. An unknown name fails the run. An exclusive suite cannot be run together with other suites. `-o` accepts `text` (default), `json`, `yaml`. |
| `hvperf config template` / `validate -c <file>` | `template` prints a YAML config with every user-settable option and its default. `validate` checks a config file's section names and keys. See [Configuration file](#configuration-file-for-parameters-overrides). |
| `hvperf tool install -t <tar.gz>` / `list` / `uninstall [-y]` | Install, list or remove the benchmark tools in `~/.hvperf/tools`. See [Setting up the tools](#setting-up-the-tools). |
| `hvperf version [--client-only]` | Print the client version and, unless `--client-only` is set, the cluster's server version. |

`run` also takes `--keep-alive` (default `false`), which decides what happens to
the test namespace once the run finishes. By default the namespace and
everything in it is deleted afterwards — but only when it is the default
`harvester-perf-system`. Pass `--keep-alive=true` to keep the namespace and its
resources around for inspection. A custom `--namespace` is never deleted and its
resources are not cleaned up; a warning is logged when cleanup is skipped.

Results are written to stdout; suite progress is logged to stderr, so
`hvperf run ... -o json > results.json` keeps the two streams separate. Pass
`-q`/`--quiet` to silence the progress logging, or `-v <level>` to raise it.
Results are printed even when a suite fails, so partial output is not lost.

`-ojson` outputs the test suite result in JSON format; great for letting an
agent compare results across multiple runs.

### Setting up the tools

Some suites need extra binaries: `etcd-benchmark` uses `etcdctl` and
`benchmark`, and `network-benchmark` uses `netperf`, `netserver` and `iperf3` (a
statically linked build, without OpenSSL). `hvperf run` reads them from
`~/.hvperf/tools`. Set that directory up with `hvperf tool`:

```bash
# install from an http(s) URL or a local .tar.gz: the release asset, the copy
# inside the extracted release archive, or one built locally
hvperf tool install -t https://github.com/harvester/harvester-perf/releases/download/<tag>/hvperf-tools-<version>.tar.gz
hvperf tool install -t ./hvperf-<version>/hvperf-tools-<version>.tar.gz
hvperf tool install --tool-source ./dist/hvperf-tools-<version>.tar.gz

# show what is installed
hvperf tool list

# remove ~/.hvperf/tools (prompts for confirmation; -y/--skip-confirm to skip)
hvperf tool uninstall
```

Each release publishes the tools tarball as its own asset on the releases page.
The same file also ships inside the release archive, at
`hvperf-<version>/hvperf-tools-<version>.tar.gz`. For development, `make dist/tools` builds it locally into `./dist/` (inside
a container; honours `ETCD_VERSION`, `NETPERF_VERSION` and `IPERF3_VERSION`).

The archive must be a `.tar.gz` of regular files (the tool binaries); other
entry types are skipped. Files are extracted flat into the tools directory,
overwriting existing ones.

`make dist/tools` builds only the tools tarball
(`./dist/hvperf-tools-<version>.tar.gz`), not `hvperf`; `make go/build` builds
`hvperf`. The etcd tools are built from the etcd source at the Makefile's
`ETCD_VERSION` (currently `v3.7.3`).

### Configuration File For Parameters Overrides

Test suites parameters can be overridden via a configuration file, using the
`--config` flag.

```bash
hvperf run vm-density --config ~/my-cluster.yaml
```

The file is YAML with one section per suite, keyed by suite name, plus an
optional `global` section for settings shared by all suites. Only the parameters
you want to change need to be listed; everything else keeps its default. Keys are
camelCase option names, matched case-insensitively (`etcdEndpoints`, not `etcd-endpoints`).

```yaml
global:
  jobPodImageTag: "15.7"
  jobPodReadyTimeout: 10m
storage-kbench:
  testSize: 20G
```

Any unknown suite name or unknown key inside a section fails the run.

To start from the defaults, generate a template, trim it to the keys you
change, and check it before the run:

```bash
hvperf config template > my.yaml
hvperf config validate -c my.yaml
hvperf run storage-kbench --config my.yaml
```

The template has a `global` section and one section per suite that has user
options. Test suites with no configurable options are left out.
`validate` checks section names and the keys directly under each section. It
does not check nested keys (for example under `vm-density.vmi`) or value types
yet.

## Development

See [DEVELOPMENT.md](DEVELOPMENT.md) for information on building, testing and
additional development details.

## Release

```bash
make release
```

Artifacts are stored in `./dist-<version>/hvperf-<version>.tar.gz`.

Pushing a `v*` tag runs the `release` workflow, which publishes the release
archive, the tools tarball (`hvperf-tools-<version>.tar.gz`) and an SPDX SBOM
(`hvperf.spdx.json`) as a GitHub prerelease, with signed build provenance and
SBOM attestations for both tarballs. Verify a downloaded tarball with (same
commands for `hvperf-tools-<version>.tar.gz`):

```bash
# build provenance
gh attestation verify hvperf-<version>.tar.gz -R harvester/harvester-perf

# SBOM
gh attestation verify hvperf-<version>.tar.gz -R harvester/harvester-perf \
  --predicate-type https://spdx.dev/Document/v2.3
```

## License

Apache 2.0 — see [LICENSE](LICENSE).
