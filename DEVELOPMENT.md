# Development

Everything you need to know about developing and contributing to this project.

## Table of contents

- [Repository layout](#repository-layout)
- [Building](#building)
- [Adding a suite](#adding-a-suite)
  - [Kubernetes helpers](#kubernetes-helpers)
- [Design Abstraction](#design-abstraction)
  - [Test suites](#test-suites)
  - [Configuration](#configuration)
  - [The `config` command](#the-config-command)
  - [Result types](#result-types)
  - [Errors](#errors)

## Repository layout

```
.
├── main.go                # entry point; blank-imports internal/suites to register built-ins
├── cmd/                   # cobra command tree (root, list, run, version) and k8s client setup
├── pkg/suites/            # public API: Suite interface, registry, options, results, marshalling
├── pkg/k8s/               # cluster helpers the suites share: namespaces, jobs, exec, logs, pod monitors
├── internal/suites/
│   ├── density/           # density suite
│   ├── etcd/              # etcd-benchmark suite
│   ├── network/           # network-benchmark suite (netperf, iperf3)
│   ├── nodes/             # node-capacity suite
│   ├── resourcefootprint/ # system-footprint suite
│   ├── storage/           # storage-kbench suite
│   └── options/           # GlobalOptions and the viper decode helpers for suite options structs
├── skills/hvperf/         # agent skill shipped with the binary; references/METRICS.md explains the metrics
├── Dockerfile             # multi-stage: etcd tools + hvperf -> BCI base runtime
└── Makefile               # containerised build, test and tools targets
```

## Building

The Makefile runs the Go toolchain inside the SUSE BCI golang image, so Docker
is the only hard prerequisite.

```bash
make go/build     # compile ./dist/hvperf
make go/test      # go test -cover -race -shuffle=on ./...
make release      # clean dist/, build all, write ./dist-<CLI_VERSION>/hvperf-<CLI_VERSION>.tar.gz
```

`go/test` builds with `--output=type=cacheonly` so no untagged image is left
behind. This needs BuildKit (docker buildx); it is untested with
`DOCKER=podman`.

Useful overrides:

| Variable | Default | Purpose |
| --- | --- | --- |
| `IMAGE_PLATFORMS` | `linux/amd64` | Target platform for `go/build`, `go/test` and `dist/tools` (and `release`, through them) |
| `HVPERF_VERSION` | `0.0.1` | Version prefix; `CLI_VERSION` becomes `<version>+<short-sha>[-dirty]` |
| `BCI_GO_TAG` | `1.26` | Tag of `registry.suse.com/bci/golang` used to build and test |
| `ETCD_VERSION` | `v3.7.3` | etcd version the `dist/tools` target builds `etcdctl` and `benchmark` from |
| `NETPERF_VERSION` | pinned commit | netperf commit the `dist/tools` target builds `netperf` and `netserver` from |
| `IPERF3_VERSION` | `3.22` | iperf3 version the `dist/tools` target builds |

```bash
IMAGE_PLATFORMS=linux/arm64 make go/build
```

To build natively instead, Go 1.26+ works directly: `go build -o hvperf .`

## Adding a suite

1. Create a package under `internal/suites/<name>/`.
2. Implement `pkg/suites.Suite`:

   ```go
   type MySuite struct {
       pkgsuites.SuiteMarshaler
       *pkgsuites.Clients
   }

   func (s *MySuite) Name() string        { return "my-suite" }
   func (s *MySuite) Description() string { return "what it measures" }
   func (s *MySuite) IsExclusive() bool   { return false }
   func (s *MySuite) RunE(ctx context.Context, runID, namespace string) pkgsuites.SuiteResult
   func (s *MySuite) OptionsSchema() (pkgsuites.Options, error) // see step 3 and "The config command"
   func (s *MySuite) Requirements() []pkgsuites.Requirement {
       return []pkgsuites.Requirement{pkgsuites.RequirementPodExecAllowed}
   }
   func (s *MySuite) SetClients(c *pkgsuites.Clients)
   ```

   Embedding `SuiteMarshaler` and setting `s.Marshal = s` at construction gives
   the suite its `list` table row and its JSON/YAML form for free.

   `Requirements()` lists what the suite needs from the cluster; `hvperf list`
   shows it in the REQUIREMENTS column and as `requirements` in JSON/YAML. Reuse
   the predefined `pkgsuites.Requirement*` values in `pkg/suites/suite.go`, or add
   one there. Each has a `MissingPolicy`: `fail` means the suite or case errors
   when the requirement is missing, `skip` means the affected cases are skipped.
   The policy only *describes* what the suite does; nothing enforces it. It is
   meant to guide AI agent in its plan-validate-execute cycle, and to help users
   understand why a suite may not run. Real code-level enforcement implementation
   may be added in the future. Pick the value that matches your code.

   `runID` is generated once per `hvperf run` invocation and shared by every
   suite in it — use it to name and label anything the suite creates, and echo
   it back in the `SuiteResult`. `namespace` is where those resources belong.
   Record each check as a `CaseResult`; `Objects` is rendered as `(Kind)
   namespace/name` in the text output, and a case that could not be run for an
   environmental reason should set `State` to `CaseResultStateSkipped` instead
   of erroring. Build a case with `NewCaseResult(name, start, end)` and chain
   the `With*` builders (`WithCmdResults`, `WithMetricResults`, `WithError`,
   `WithSkipped`, ...); each call replaces its field, and every builder except
   `WithRuntimeObjects` re-finalizes `State` for you. `WithSkipped` wins: once a
   case is skipped, no later error or result changes its state, because a skip
   is the suite author's explicit decision. `WithError(nil)` does nothing, so
   you can pass an unchecked `err` without failing the case.

3. Give the suite a typed options struct and a constructor
   (`storage/kbench.go` `KBenchOptions` is the reference). Settings shared
   across suites — namespaces, job pod image and timeouts, the monitoring addon
   coordinates — live in `options.GlobalOptions`
   (`internal/suites/options/default.go`); embed it:

   ```go
   type MyOptions struct {
       *options.GlobalOptions `mapstructure:",squash" yaml:"-"`

       Concurrency int    `yaml:"concurrency"`
       ToolPath    string `yaml:"-"` // set by code, never by users
   }

   func NewMyOptions(suiteName string) (*MyOptions, error) {
       opts := &MyOptions{GlobalOptions: options.NewGlobalOptions(), Concurrency: 4}
       if err := options.DecodeKey("global", &opts.GlobalOptions); err != nil {
           return nil, err
       }
       if err := options.DecodeKey(suiteName, &opts); err != nil {
           return nil, err
       }
       return opts, nil
   }
   ```

   Call `NewMyOptions(s.Name())` inside `RunE`. Give every user-settable field
   an explicit camelCase `yaml:"..."` tag; its default is whatever the
   constructor sets. Tag fields users must not set (tool local paths, remote
   copy dirs, tool output formats, container names) `yaml:"-"`. Do not use
   `mapstructure:"-"` for this: the YAML encoder ignores it, so the field would
   leak into `hvperf config template`. Validate cross-field constraints after
   decoding. Passing the struct through `pkgsuites.ToSuiteParams` into
   `SuiteResult.Params` records the effective configuration in the results.
   See [Configuration](#configuration).

   `OptionsSchema()` dumps the default options with `go.yaml.in/yaml/v4` and
   loads the result into a `pkgsuites.Options` map keyed by option name, without
   the suite name (the caller adds it). A suite with no user options may return
   `pkgsuites.Options{}`.

   ```go
   func (s *MySuite) OptionsSchema() (pkgsuites.Options, error) {
       opts := &MyOptions{GlobalOptions: options.NewGlobalOptions(), Concurrency: 4}
       b, err := yaml.Dump(opts)
       if err != nil {
           return nil, err
       }
       var schema pkgsuites.Options
       if err := yaml.Load(b, &schema); err != nil {
           return nil, err
       }
       return schema, nil
   }
   ```

   Suites with options share a `defaultOptions()` helper between `OptionsSchema()`
   and `New<X>Options()`, so the template and the run use the same defaults.
   Pin the keys and defaults in a `TestOptionsSchema` test.

4. Register it from the package's `init()`:

   ```go
   func init() { pkgsuites.Register(NewMySuite()) }
   ```

5. Blank-import the package from `internal/suites/register.go` so `main` pulls
   it in.

Names are the registry key — two suites with the same `Name()` silently
overwrite each other. Suites should honour `ctx` cancellation and clean up
anything they create in the cluster.

### Kubernetes helpers

Before writing client-go code in a suite, check `pkg/k8s` for a shared helper.
Run `go doc -all ./pkg/k8s` for signatures and behaviour.

Never delete namespaces by hvperf labels. `EnsureNamespace` also labels a
namespace that already existed, such as one passed with `-n`. Helper pods run
privileged; read the pitfalls in `AGENTS.md` before you change their spec.

## Design Abstraction

### Test suites

Suites are either **exclusive** or non-exclusive. Exclusive suites impose stress
on the cluster through stress loaders such as `fio`, which may temporarily
degrade the cluster's overall performance and stability. They are therefore not
suitable to run alongside other suites, to avoid worsening the cluster's
condition; `hvperf run` rejects an exclusive suite combined with any other
suite. The flag is reported by `hvperf list`, along with each suite's
requirements.

| Suite | Exclusive | What it does |
| --- | --- | --- |
| `node-capacity` | no | Assess node resource capacity: per-node OS info and disk info via a privileged `hostPID` daemonset. |
| `etcd-benchmark` | yes | Exercises the cluster's etcd from a privileged `hostNetwork` job pod. |
| `system-footprint` | no | Measures the cluster's resource footprint: per-namespace CPU/memory usage and requests, host memory, and node allocatable, via Prometheus queries. |
| `density` | yes | Import a VM image, ramp up VMs concurrently until failure, and record VMI boot-latency percentiles (p50/p95/p99). |
| `network-benchmark` | yes | Run netperf `TCP_STREAM`, `TCP_CRR`, `TCP_RR`, `UDP_STREAM` and `UDP_RR`, then iperf3 `TCP_STREAM` and `UDP_STREAM`, between a server and a client job pod (pod network, same or different nodes), recording throughput and latency. The `netperf`/`netserver`/`iperf3` binaries are copied into the pods from the tools directory. |
| `storage-kbench` | yes | Run Longhorn's `kbench` job against a fresh PVC to benchmark bandwidth, IOPS and latency, then read the matching Longhorn metrics from Prometheus. |

### Configuration

Options are read with [viper](https://github.com/spf13/viper) and decoded into
each suite's typed options struct.

- `hvperf run --config <file>` loads the YAML file in `PersistentPreRunE`
  (`cmd/run.go`). Top-level keys must be `global` or a registered suite
  `Name()`; `validateConfig` rejects anything else before any suite runs.
- The CLI sets `toolsDir` and `outputFormat` with `viper.Set`. They are not
  accepted in the file (they fail `validateConfig` as unknown keys).
- When a suite runs, its `New<X>Options(suiteName)` starts from the defaults,
  decodes the `global` section, then the suite's own section.
- `options.DecodeKey` sets `ErrorUnused`: an unknown key in a section is an
  error (`has invalid keys: ...`). The decoder reads the `mapstructure` tag,
  then the `yaml` tag (`TagNames`), and uses the first one that is set. So a
  field tagged `yaml:"-"` is rejected too, and the embedded `GlobalOptions`
  keeps its `mapstructure:",squash"`. Keys match tag names case-insensitively;
  separators are not normalized, so `test-size` does not match `testSize`.
- Decode hooks convert strings to `resource.Quantity` (an empty string gives a
  zero Quantity), durations (`30s`), and comma-separated slices.
- Section keys and value types are only checked when the suite decodes them,
  so a bad key in a later suite fails after earlier suites have run.

### Result types

A `SuiteResult` holds one `CaseResult` per check the suite ran. Each
`CaseResult` records what it did in whichever of these it produced —
a case can populate more than one:

| Type | Use it for |
| --- | --- |
| `CmdResult` | The result of executing a command in a test case — e.g. `exec`-ing into a helper pod. `Stdout`/`Stderr` hold the command's output streams. |
| `MetricResult` | The result of a Prometheus query run in a test case — e.g. reading etcd metrics after a benchmark. `Samples` holds the returned vector, `Warnings` any promclient warnings. |
| `PodLogResult` | The logs of a pod in a test case — e.g. the `kbench` job pod's output. `Subject` names the pod, `Logs` holds its output. |
| `K8sResourceResult` | The result of querying Kubernetes/node resources in a test case — e.g. `node-capacity`'s per-node OS and disk info. `Data` is a flat map of the resource's spec/status attributes. |

### Errors

Every result type carries its own `Err`, at a different scope:

| Field | Scope |
| --- | --- |
| `SuiteResult.Err` | The suite itself failed outside any single case — e.g. setup or cleanup shared by the whole suite. |
| `CaseResult.Err` | The case failed outside a specific command/query — e.g. a namespace or daemonset never became ready. Setting it marks the case errored immediately, before its `CmdResults`/`MetricResults`/`K8sResourceResults` are even considered. |
| `CmdResult.Err` | One `exec`'d command failed. |
| `MetricResult.Err` | One Prometheus query failed. |
| `PodLogResult.Err` | Fetching one pod's logs failed. |
| `K8sResourceResult.Err` | One resource query failed (this is the one `error`-typed field; the others are `string`). |

`CaseResult.FinalizeState()` rolls all of the above up into the case's
`State`: any non-empty `Err`, or any error in `CmdResults`, `MetricResults`,
`PodLogResults`, or `K8sResourceResults`, marks the case `CaseResultStateErrored`.
`NewCaseResult` and the `With*` builders call it for you.
