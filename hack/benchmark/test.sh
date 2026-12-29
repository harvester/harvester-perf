#!/usr/bin/env bash
# shellcheck disable=SC2016 # stub bodies are single-quoted; they expand when the stub runs
# Offline tests for hack/benchmark/*.sh. Each test_* function runs in a fresh
# temp dir ($T) with stub binaries in $T/bin first on PATH.
# Usage: bash hack/benchmark/test.sh
set -uo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

fail() {
	echo "  $*" >&2
	return 1
}

# stub <name> <body>: write an executable stub script into $T/bin.
stub() {
	printf '#!/usr/bin/env bash\n%s\n' "$2" >"$T/bin/$1"
	chmod +x "$T/bin/$1"
}

# --- run-suites.sh ---------------------------------------------------------

hvperf_stub() {
	stub hvperf '
echo "$@" >>"$T/hvperf.log"
[[ "$2" == bad ]] && exit 3
echo "[{\"name\":\"$2\"}]"'
	export HVPERF="$T/bin/hvperf" TARGET_KUBECONFIG="$T/kubeconfig"
}

test_run_suites_trims_and_records() {
	hvperf_stub
	"$DIR/run-suites.sh" "$T/out" "etcd-benchmark, vm-density" || fail "exit $?" || return
	[[ $(wc -l <"$T/out/runs.tsv") -eq 2 ]] || fail "want 2 lines in runs.tsv" || return
	[[ $(cut -f1 "$T/out/runs.tsv" | paste -sd,) == "etcd-benchmark,vm-density" ]] || fail "suites: $(cut -f1 "$T/out/runs.tsv")" || return
	[[ $(cut -f4 "$T/out/runs.tsv" | paste -sd,) == "0,0" ]] || fail "exit codes: $(cut -f4 "$T/out/runs.tsv")" || return
	[[ $(cat "$T/out/vm-density.json") == '[{"name":"vm-density"}]' ]] || fail "vm-density.json: $(cat "$T/out/vm-density.json")"
}

test_run_suites_keeps_going_on_failure() {
	hvperf_stub
	"$DIR/run-suites.sh" "$T/out" "bad,etcd-benchmark" || fail "exit $?" || return
	[[ $(cut -f1,4 "$T/out/runs.tsv" | tr '\t\n' ':,') == "bad:3,etcd-benchmark:0," ]] || fail "runs.tsv: $(cat "$T/out/runs.tsv")"
}

test_run_suites_passes_config() {
	hvperf_stub
	CONFIG=x.yaml "$DIR/run-suites.sh" "$T/out" "etcd-benchmark" || fail "exit $?" || return
	grep -qxF "run etcd-benchmark -o json --kubeconfig $TARGET_KUBECONFIG --config x.yaml" "$T/hvperf.log" || fail "log: $(cat "$T/hvperf.log")" || return
	: >"$T/hvperf.log"
	(unset CONFIG; "$DIR/run-suites.sh" "$T/out2" "etcd-benchmark") || fail "exit $?" || return
	grep -qxF "run etcd-benchmark -o json --kubeconfig $TARGET_KUBECONFIG" "$T/hvperf.log" || fail "log: $(cat "$T/hvperf.log")"
}

# --- publish.sh ------------------------------------------------------------

publish_env() {
	export VERSION=v1.9.1 IMAGE_URL=http://h/iso HVPERF_COMMIT=abc CLUSTER_NAME=hvperf-42 \
		INVENTORY=hp-43 NODE_COUNT=1 RUN_URL=http://run/42 RUN_ID=42
	mkdir -p "$T/out" "$T/results"
}

test_publish_layout_and_meta() {
	publish_env
	printf 'etcd-benchmark\t2026-12-29T01:02:03Z\t2026-12-29T02:00:00Z\t0\n' >"$T/out/runs.tsv"
	echo '[{"name":"etcd-benchmark"}]' >"$T/out/etcd-benchmark.json"
	"$DIR/publish.sh" "$T/out" "$T/results" || fail "exit $?" || return
	local d="$T/results/runs/v1.9.1/etcd-benchmark/20261229T010203Z-42"
	cmp -s "$d/result.json" "$T/out/etcd-benchmark.json" || fail "result.json differs" || return
	jq -e '.exitCode == 0 and .nodeCount == 1 and .inventories == ["hp-43"] and .suite == "etcd-benchmark"
		and .cluster == "hvperf-42" and .harvesterVersion == "v1.9.1" and .startedAt == "2026-12-29T01:02:03Z"
		and .finishedAt == "2026-12-29T02:00:00Z" and .hvperfCommit == "abc" and .runURL == "http://run/42"
		and .imageURL == "http://h/iso"' "$d/meta.json" >/dev/null || fail "meta.json: $(cat "$d/meta.json")"
}

test_publish_no_result_on_invalid_json() {
	publish_env
	printf 'bad\t2026-12-29T01:02:03Z\t2026-12-29T01:02:04Z\t3\n' >"$T/out/runs.tsv"
	: >"$T/out/bad.json"
	"$DIR/publish.sh" "$T/out" "$T/results" || fail "exit $?" || return
	local d="$T/results/runs/v1.9.1/bad/20261229T010203Z-42"
	jq -e '.exitCode == 3' "$d/meta.json" >/dev/null || fail "meta.json: $(cat "$d/meta.json")" || return
	[[ ! -e "$d/result.json" ]] || fail "result.json should not exist"
}

test_publish_refuses_overwrite() {
	publish_env
	printf 'a\t2026-12-29T01:02:03Z\t2026-12-29T01:02:04Z\t0\nb\t2026-12-29T01:02:05Z\t2026-12-29T01:02:06Z\t0\n' >"$T/out/runs.tsv"
	echo '[]' >"$T/out/a.json"
	echo '[]' >"$T/out/b.json"
	mkdir -p "$T/results/runs/v1.9.1/b/20261229T010205Z-42"
	echo keep >"$T/results/runs/v1.9.1/b/20261229T010205Z-42/meta.json"
	if "$DIR/publish.sh" "$T/out" "$T/results" 2>/dev/null; then fail "want non-zero exit"; return; fi
	[[ $(cat "$T/results/runs/v1.9.1/b/20261229T010205Z-42/meta.json") == keep ]] || fail "existing dir modified" || return
	[[ ! -e "$T/results/runs/v1.9.1/a" ]] || fail "suite a written despite conflict"
}

# --- runner ----------------------------------------------------------------

main() {
	local failed=0 t
	for t in $(declare -F | awk '{print $3}' | grep '^test_'); do
		T="$(mktemp -d)"
		export T
		mkdir -p "$T/bin"
		if (PATH="$T/bin:$PATH" "$t"); then
			echo "PASS $t"
		else
			echo "FAIL $t"
			failed=1
		fi
		rm -rf "$T"
	done
	return "$failed"
}

main
