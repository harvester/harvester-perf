# AGENTS.md

`hvperf` — Go CLI that runs benchmark suites against Harvester clusters. Layout and design:
[DEVELOPMENT.md](DEVELOPMENT.md). Metrics: [METRICS.md](skills/hvperf/references/METRICS.md). Go version: `go.mod`.

## Commands

Go runs inside a container (Docker + BuildKit required); `go` directly also works.

```bash
make go/build   # ./dist/hvperf
make go/test    # go test -cover -race -shuffle=on ./...
make go/lint    # golangci-lint run (linters + gofmt check, see .golangci.yml)
make dist/tools # etcd/netperf/iperf3 binaries into ./dist
make release    # ./dist-<CLI_VERSION>/hvperf-<CLI_VERSION>.tar.gz
```

## Conventions

- Suite names are registry keys; a duplicate `Name()` silently overwrites the other suite.
- Suite options are a typed `<X>Options` struct embedding `*options.GlobalOptions` (`mapstructure:",squash" yaml:"-"`).
  `New<X>Options(suiteName, ...)` takes `suiteName` first; suites that use local tools also take `toolsDir` and
  `outputFormat` (the codegen skeleton's form). It sets defaults, then `options.DecodeKey("global", ...)`, then
  `DecodeKey(suiteName, ...)`.
  Unknown keys are errors. User-settable fields get explicit camelCase `yaml:"..."` tags. Tag fields users must not set
  (tool paths, output formats, container names) `yaml:"-"`, not `mapstructure:"-"`: the template is built with yaml,
  which ignores mapstructure tags. The decoder reads `mapstructure,yaml` (first set wins), so `yaml:"-"` also rejects them.
- Suites honour `ctx` cancellation and delete what they create in the cluster, labelled with `runID`.
- A case that cannot run for an environmental reason is `CaseResultStateSkipped`,
not an error. e.g., monitoring add-on is not enabled
- Build results with `NewCaseResult(name, start, end)` plus `With*` builders, not struct literals.
  `WithSkipped` is terminal: later `With*` calls never change a SKIP state. `WithError(nil)` is a no-op.
- Unit tests sit beside the code as `*_test.go`, standard `testing`, table-driven with `t.Run`.
- Use `pkg/k8s` helpers before writing raw client-go; `go doc -all ./pkg/k8s` lists them.

## Adding a suite

Run `make codegen SUITE_NAME=<name> [PACKAGE_NAME=<pkg>] DESCRIPTION="<text>"`. It writes
`internal/suites/<pkg>/suite.go` and `doc.go`. A hyphenated name gives invalid Go identifiers; rename the types by hand.
Then:

1. Blank-import the package in `internal/suites/register.go`. Codegen does not; without it the suite never registers.
2. Set `Requirements()` (the policy must match what the code does) and `IsExclusive()`.
3. Pin the option keys and defaults in `TestOptionsSchema` (pattern: `storage/kbench_test.go`).
4. Document it: `DEVELOPMENT.md` (suite table, layout), `skills/hvperf/references/METRICS.md`.

Conventions: DEVELOPMENT.md "Adding a suite".

## Maintenance matrix

| Change | Also update |
|---|---|
| New or renamed suite option | The suite's `<X>Options` struct and its `New<X>Options()` default, and its `TestOptionsSchema` expectation; global ones in `internal/suites/options/default.go` |
| New suite | `internal/suites/register.go`, `DEVELOPMENT.md` suite table + layout, `skills/hvperf/references/METRICS.md` |
| New or changed PromQL query, or new metric | `skills/hvperf/references/METRICS.md` (the `hvperf` skill reads it to interpret results) |
| What a suite needs, or how it reacts when a requirement is missing | The suite's `Requirements()` (`fail` vs `skip` policy) |
| New or renamed `Requirement` in `pkg/suites/suite.go` | `skills/hvperf/SKILL.md` Requirements table (how the agent checks it) |
| `pkg/suites/result.go` result types | `pkg/suites/marshal.go`, `DEVELOPMENT.md` result-types table |
| Tool version (`ETCD_VERSION`, `IPERF3_VERSION`, `NETPERF_VERSION`) | `Makefile`, `DEVELOPMENT.md` overrides table |
| Go version | `go.mod`, `BCI_GO_TAG` in `Makefile`, `README.md` requirements |

## Common pitfalls

- Helper pods run privileged (`pkg/k8s/job.go`, `pkg/k8s/daemonset.go`); network and storage suites reset `HostNetwork`
  to false for pod-network cases — keep that when copying a job spec.
- `EnsureNamespace` labels pre-existing namespaces too (e.g. `-n default`); never delete namespaces by hvperf labels.
- `validateConfig` (`cmd/run.go`) checks top-level keys only. Section keys and value types fail later, when the
  suite's `New<X>Options()` decodes during its `RunE` — after earlier suites have already run.
- `hvperf config validate` (`cmd/config.go`) checks section names and first-level keys only (case-insensitive). It
  skips nested keys (`vm-density.vmi.*`) and value types, and rejects global keys inside a suite section, which `run`
  accepts via the squash. A file that passes `validate` can still fail at `run`. A full rework is planned.
- `Requirement.MissingPolicy` is not enforced; it only describes the suite. A `skip` policy on code that returns
  `WithError` (or the reverse) misleads `hvperf list` users and the `hvperf` skill.
- Exclusive suites cannot run with any other suite; set `IsExclusive()` for anything that stresses the cluster.

## Done means

- `make go/lint` exits 0.
- `make go/test` exits 0.
- A behaviour change ships with a test that fails without the change.
- A change to the `SuiteResult` JSON/YAML shape (`pkg/suites/marshal.go`, `pkg/suites/result.go`) updates
  `marshal_test.go`.

## Never merges without a human

A person has to have **read this diff** before it lands. Telling an agent "merge it when you're done" is
approving a goal, not this change — so it does not count for anything on this list. Everywhere else it counts
fine, which is the point of having a list.

- Anything in `pkg/k8s/job.go` or `pkg/k8s/daemonset.go` that changes pod `SecurityContext`, `HostPID`,
  `HostNetwork` or volume mounts
- Anything that changes the shape of `SuiteResult` output (`pkg/suites/marshal.go`, `pkg/suites/result.go`)
- Anything that changes the exported `Suite` interface in `pkg/suites/suite.go`
- `Dockerfile` base image or pinned tool digests/versions

## Docs

`README.md` (usage), `DEVELOPMENT.md` (design, adding a suite), `skills/hvperf/references/METRICS.md` (collected metrics; ships with the `hvperf` skill). No changelog
yet: no tags released.
