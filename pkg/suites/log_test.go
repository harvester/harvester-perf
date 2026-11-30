package suites

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"k8s.io/klog/v2"
	"k8s.io/klog/v2/ktesting"
)

func TestProgressReporterLogging(t *testing.T) {
	const (
		suite = "etcd-benchmark"
		cse   = "etcd healthcheck"
	)

	testCases := []struct {
		name    string
		call    func(ctx context.Context, p *ProgressReporter)
		wantOut string
		wantMsg string
	}{
		{
			name: "SuiteStart",
			call: func(ctx context.Context, p *ProgressReporter) {
				p.SuiteStart(ctx, suite, 1)
			},
			wantOut: "[1/3] etcd-benchmark: running... (id=run-123)\n",
			wantMsg: "test suite started",
		},
		{
			name: "SuiteDone",
			call: func(ctx context.Context, p *ProgressReporter) {
				p.SuiteDone(ctx, suite, 1, 2500*time.Millisecond)
			},
			wantOut: "[1/3] etcd-benchmark: finished (2.5s)\n",
			wantMsg: "test suite completed",
		},
		{
			name: "CaseStart",
			call: func(ctx context.Context, p *ProgressReporter) {
				p.CaseStart(ctx, suite, cse)
			},
			wantOut: "\r\033[K[etcd-benchmark] etcd healthcheck: running...",
			wantMsg: "test case started",
		},
		{
			name: "CaseDone passed",
			call: func(ctx context.Context, p *ProgressReporter) {
				p.CaseDone(ctx, suite, cse, CaseResultStatePassed, 150*time.Millisecond)
			},
			wantOut: "\r\033[K[etcd-benchmark] etcd healthcheck: ✓ (150ms)\n",
			wantMsg: "test case completed",
		},
		{
			name: "CaseDone errored",
			call: func(ctx context.Context, p *ProgressReporter) {
				p.CaseDone(ctx, suite, cse, CaseResultStateErrored, 150*time.Millisecond)
			},
			wantOut: "\r\033[K[etcd-benchmark] etcd healthcheck: ✗ (150ms)\n",
			wantMsg: "test case completed",
		},
		{
			name: "CaseDone skipped",
			call: func(ctx context.Context, p *ProgressReporter) {
				p.CaseDone(ctx, suite, cse, CaseResultStateSkipped, 150*time.Millisecond)
			},
			wantOut: "\r\033[K[etcd-benchmark] etcd healthcheck: ! (150ms)\n",
			wantMsg: "test case completed",
		},
		{
			name: "CaseDone unknown state",
			call: func(ctx context.Context, p *ProgressReporter) {
				p.CaseDone(ctx, suite, cse, CaseResultStateUnknown, 150*time.Millisecond)
			},
			wantOut: "\r\033[K[etcd-benchmark] etcd healthcheck: ! (150ms)\n",
			wantMsg: "test case completed",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name+" at V0 writes progress and logs nothing", func(t *testing.T) {
			ctx, logs := newLogCtx(t, 0)
			var out bytes.Buffer

			tc.call(ctx, NewProgressReporter(&out, "run-123", 3))

			if got := out.String(); got != tc.wantOut {
				t.Errorf("output = %q, want %q", got, tc.wantOut)
			}
			if got := logs.Data(); len(got) != 0 {
				t.Errorf("got %d log entries, want 0:\n%s", len(got), logs.String())
			}
		})

		for _, v := range []int{1, 5} {
			t.Run(fmt.Sprintf("%s at V%d logs info and writes nothing", tc.name, v), func(t *testing.T) {
				ctx, logs := newLogCtx(t, v)
				var out bytes.Buffer

				tc.call(ctx, NewProgressReporter(&out, "run-123", 3))

				if out.Len() != 0 {
					t.Errorf("output = %q, want empty", out.String())
				}
				got := logs.Data()
				if len(got) != 1 {
					t.Fatalf("got %d log entries, want 1:\n%s", len(got), logs.String())
				}
				if got[0].Type != ktesting.LogInfo || got[0].Message != tc.wantMsg {
					t.Errorf("entry = %s %q, want %s %q", got[0].Type, got[0].Message, ktesting.LogInfo, tc.wantMsg)
				}
			})
		}
	}
}

func TestProgressReporterCaseDoneLogsResultAndDuration(t *testing.T) {
	ctx, logs := newLogCtx(t, 1)
	p := NewProgressReporter(&bytes.Buffer{}, "run-123", 3)

	p.CaseDone(ctx, "s", "c", CaseResultStateErrored, 1234567*time.Microsecond)

	got := logs.Data()
	if len(got) != 1 {
		t.Fatalf("got %d log entries, want 1:\n%s", len(got), logs.String())
	}
	if v, _ := kvValue(got[0].ParameterKVList, "result"); v != CaseResultStateErrored {
		t.Errorf("result = %v, want %v", v, CaseResultStateErrored)
	}
	if v, _ := kvValue(got[0].ParameterKVList, "duration"); v != 1235*time.Millisecond {
		t.Errorf("duration = %v, want %v", v, 1235*time.Millisecond)
	}
}

func TestSuiteResultLogErrsIfVerbose(t *testing.T) {
	newSuite := func(suiteErr, caseErr error) *SuiteResult {
		cr := NewCaseResult("case-1", testStart, testEnd).WithError(caseErr)
		s := NewSuiteResult("suite-1", "run-1").WithResults([]*CaseResult{cr}).WithError(suiteErr)
		return &s
	}

	t.Run("at V0 logs nothing even with suite and case errors", func(t *testing.T) {
		ctx, logs := newLogCtx(t, 0)

		newSuite(errors.New("suite boom"), errors.New("case boom")).LogErrsIfVerbose(ctx)

		if got := logs.Data(); len(got) != 0 {
			t.Errorf("got %d log entries, want 0:\n%s", len(got), logs.String())
		}
	})

	t.Run("at V1 suite error logs exactly one test suite failed entry", func(t *testing.T) {
		ctx, logs := newLogCtx(t, 1)
		// the caller (cmd/run.go) owns the suite keys; LogErrsIfVerbose must
		// pass them through without adding its own copies.
		ctx = klog.NewContext(ctx, klog.FromContext(ctx).WithValues("suiteName", "suite-1", "runID", "run-1"))

		newSuite(errors.New("suite boom"), nil).LogErrsIfVerbose(ctx)

		got := logs.Data()
		if len(got) != 1 {
			t.Fatalf("got %d log entries, want 1:\n%s", len(got), logs.String())
		}
		e := got[0]
		if e.Type != ktesting.LogError || e.Message != "test suite failed" {
			t.Errorf("entry = %s %q, want %s %q", e.Type, e.Message, ktesting.LogError, "test suite failed")
		}
		if e.Err == nil || e.Err.Error() != "suite boom" {
			t.Errorf("err = %v, want %q", e.Err, "suite boom")
		}
		for key, want := range map[string]string{"suiteName": "suite-1", "runID": "run-1"} {
			if v, _ := kvValue(e.WithKVList, key); v != want {
				t.Errorf("%s = %v, want %q", key, v, want)
			}
			if n := kvCount(e.WithKVList, key); n != 1 {
				t.Errorf("%s appears %d times in WithKVList, want 1", key, n)
			}
		}
	})

	t.Run("at V1 no errors logs nothing", func(t *testing.T) {
		ctx, logs := newLogCtx(t, 1)

		newSuite(nil, nil).LogErrsIfVerbose(ctx)

		if got := logs.Data(); len(got) != 0 {
			t.Errorf("got %d log entries, want 0:\n%s", len(got), logs.String())
		}
	})

	t.Run("at V1 delegates to case results", func(t *testing.T) {
		ctx, logs := newLogCtx(t, 1)

		newSuite(nil, errors.New("case boom")).LogErrsIfVerbose(ctx)

		got := logs.Data()
		if len(got) != 1 || got[0].Message != "test case failed" {
			t.Fatalf("want exactly one %q entry, got:\n%s", "test case failed", logs.String())
		}
	})
}

func TestCaseResultLogErrsIfVerbose(t *testing.T) {
	testCases := []struct {
		name    string
		result  func() *CaseResult
		wantMsg string // empty: no entry expected
		wantErr string
	}{
		{
			name: "no errors",
			result: func() *CaseResult {
				cmdResults := []*CmdResult{{Cmd: "ok"}}
				metricResults := []*MetricResult{{Query: "up"}}
				return NewCaseResult("case-1", testStart, testEnd).
					WithCmdResults(cmdResults).
					WithMetricResults(metricResults).
					WithK8sResourceResults([]*K8sResourceResult{{Resource: "pods"}}).
					WithPodLogResults([]*PodLogResult{{Subject: "p"}})
			},
		},
		{
			name: "case error",
			result: func() *CaseResult {
				return NewCaseResult("case-1", testStart, testEnd).WithError(errors.New("case boom"))
			},
			wantMsg: "test case failed",
			wantErr: "case boom",
		},
		{
			name: "cmd result error",
			result: func() *CaseResult {
				cmdResults := []*CmdResult{{Cmd: "ok"}, {Cmd: "bad", Err: "cmd boom"}}
				return NewCaseResult("case-1", testStart, testEnd).WithCmdResults(cmdResults)
			},
			wantMsg: "remote command execution failed",
			wantErr: "cmd boom",
		},
		{
			name: "metric result error",
			result: func() *CaseResult {
				metricResults := []*MetricResult{{Query: "up"}, {Query: "bad", Err: "metric boom"}}
				return NewCaseResult("case-1", testStart, testEnd).WithMetricResults(metricResults)
			},
			wantMsg: "metrics collection failed",
			wantErr: "metric boom",
		},
		{
			name: "k8s resource result error",
			result: func() *CaseResult {
				return NewCaseResult("case-1", testStart, testEnd).
					WithK8sResourceResults([]*K8sResourceResult{{Resource: "pods"}, {Resource: "nodes", Err: "k8s boom"}})
			},
			wantMsg: "k8s resource query failed",
			wantErr: "k8s boom",
		},
		{
			name: "pod log result error",
			result: func() *CaseResult {
				return NewCaseResult("case-1", testStart, testEnd).
					WithPodLogResults([]*PodLogResult{{Subject: "p1"}, {Subject: "p2", Err: "podlog boom"}})
			},
			wantMsg: "pod log query failed",
			wantErr: "podlog boom",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name+" at V0 logs nothing", func(t *testing.T) {
			ctx, logs := newLogCtx(t, 0)

			tc.result().LogErrsIfVerbose(ctx)

			if got := logs.Data(); len(got) != 0 {
				t.Errorf("got %d log entries, want 0:\n%s", len(got), logs.String())
			}
		})

		t.Run(tc.name+" at V1", func(t *testing.T) {
			ctx, logs := newLogCtx(t, 1)

			tc.result().LogErrsIfVerbose(ctx)

			got := logs.Data()
			if tc.wantMsg == "" {
				if len(got) != 0 {
					t.Errorf("got %d log entries, want 0:\n%s", len(got), logs.String())
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("got %d log entries, want 1:\n%s", len(got), logs.String())
			}
			e := got[0]
			if e.Type != ktesting.LogError || e.Message != tc.wantMsg {
				t.Errorf("entry = %s %q, want %s %q", e.Type, e.Message, ktesting.LogError, tc.wantMsg)
			}
			if e.Err == nil || e.Err.Error() != tc.wantErr {
				t.Errorf("err = %v, want %q", e.Err, tc.wantErr)
			}
			if v, _ := kvValue(e.WithKVList, "caseName"); v != "case-1" {
				t.Errorf("caseName = %v, want %q", v, "case-1")
			}
		})
	}
}

func TestCaseResultLogErrsIfVerboseAllSources(t *testing.T) {
	ctx, logs := newLogCtx(t, 1)
	cmdResults := []*CmdResult{{Err: "cmd"}, {}}
	metricResults := []*MetricResult{{Err: "metric"}, {}}
	cr := NewCaseResult("case-1", testStart, testEnd).
		WithCmdResults(cmdResults).
		WithMetricResults(metricResults).
		WithK8sResourceResults([]*K8sResourceResult{{Err: "k8s"}, {}}).
		WithPodLogResults([]*PodLogResult{{Err: "podlog"}, {}}).
		WithError(errors.New("case"))

	cr.LogErrsIfVerbose(ctx)

	want := []string{
		"test case failed",
		"remote command execution failed",
		"metrics collection failed",
		"k8s resource query failed",
		"pod log query failed",
	}
	got := logs.Data()
	if len(got) != len(want) {
		t.Fatalf("got %d log entries, want %d:\n%s", len(got), len(want), logs.String())
	}
	for i, e := range got {
		if e.Type != ktesting.LogError || e.Message != want[i] {
			t.Errorf("entry[%d] = %s %q, want %s %q", i, e.Type, e.Message, ktesting.LogError, want[i])
		}
		if v, _ := kvValue(e.WithKVList, "caseName"); v != "case-1" {
			t.Errorf("entry[%d] caseName = %v, want %q", i, v, "case-1")
		}
	}
}

func TestCaseResultLogErrsIfVerboseCapacity(t *testing.T) {
	newCapacity := func(c *CapacityResult) *CaseResult {
		cr := NewCaseResult("case-1", testStart, testEnd)
		cr.WithCapacityResults([]*CapacityResult{c})
		return cr
	}

	t.Run("cleanup error logs exactly one error entry", func(t *testing.T) {
		ctx, logs := newLogCtx(t, 1)

		newCapacity(&CapacityResult{Resource: "virtualmachines.kubevirt.io", Max: 3, CleanupErr: "boom"}).LogErrsIfVerbose(ctx)

		errs := entriesOfType(logs.Data(), ktesting.LogError)
		if len(errs) != 1 {
			t.Fatalf("got %d error entries, want 1:\n%s", len(errs), logs.String())
		}
		e := errs[0]
		if e.Message != "capacity test resources cleanup failed" {
			t.Errorf("message = %q, want %q", e.Message, "capacity test resources cleanup failed")
		}
		if e.Err == nil || e.Err.Error() != "boom" {
			t.Errorf("err = %v, want %q", e.Err, "boom")
		}
		if v, _ := kvValue(e.WithKVList, "caseName"); v != "case-1" {
			t.Errorf("caseName = %v, want %q", v, "case-1")
		}
	})

	t.Run("ramp stop reason alone logs info not error", func(t *testing.T) {
		ctx, logs := newLogCtx(t, 1)

		newCapacity(&CapacityResult{Resource: "virtualmachines.kubevirt.io", Max: 3, Err: "stopped"}).LogErrsIfVerbose(ctx)

		got := logs.Data()
		if errs := entriesOfType(got, ktesting.LogError); len(errs) != 0 {
			t.Errorf("got %d error entries, want 0:\n%s", len(errs), logs.String())
		}
		infos := entriesOfType(got, ktesting.LogInfo)
		if len(infos) != 1 || infos[0].Message != "capacity ramp stopped" {
			t.Fatalf("want exactly one %q info entry, got:\n%s", "capacity ramp stopped", logs.String())
		}
		for key, want := range map[string]any{"resource": "virtualmachines.kubevirt.io", "max": 3, "reason": "stopped"} {
			if v, _ := kvValue(infos[0].ParameterKVList, key); v != want {
				t.Errorf("%s = %v, want %v", key, v, want)
			}
		}
	})

	t.Run("at V0 logs nothing", func(t *testing.T) {
		ctx, logs := newLogCtx(t, 0)

		newCapacity(&CapacityResult{Err: "stopped", CleanupErr: "boom"}).LogErrsIfVerbose(ctx)

		if got := logs.Data(); len(got) != 0 {
			t.Errorf("got %d log entries, want 0:\n%s", len(got), logs.String())
		}
	})
}

// newLogCtx returns a context carrying a per-test ktesting logger at verbosity
// v, plus the buffer capturing its structured entries. No klog global state is
// touched.
func newLogCtx(t *testing.T, v int) (context.Context, ktesting.Buffer) {
	t.Helper()
	logger := ktesting.NewLogger(t, ktesting.NewConfig(ktesting.Verbosity(v), ktesting.BufferLogs(true)))
	underlier, ok := logger.GetSink().(ktesting.Underlier)
	if !ok {
		t.Fatalf("ktesting sink %T does not implement ktesting.Underlier", logger.GetSink())
	}
	return klog.NewContext(context.Background(), logger), underlier.GetBuffer()
}

// kvValue returns the value for key in a logr key/value list.
func kvValue(kvs []any, key string) (any, bool) {
	// index i is the key, i+1 is the value
	for i := 0; i+1 < len(kvs); i += 2 {
		if k, ok := kvs[i].(string); ok && k == key {
			return kvs[i+1], true
		}
	}
	return nil, false
}

// kvCount returns how many times key appears in a logr key/value list.
func kvCount(kvs []any, key string) int {
	n := 0
	for i := 0; i+1 < len(kvs); i += 2 {
		if k, ok := kvs[i].(string); ok && k == key {
			n++
		}
	}
	return n
}

func entriesOfType(log ktesting.Log, typ ktesting.LogType) ktesting.Log {
	var out ktesting.Log
	for _, e := range log {
		if e.Type == typ {
			out = append(out, e)
		}
	}
	return out
}
