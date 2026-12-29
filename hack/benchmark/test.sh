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
