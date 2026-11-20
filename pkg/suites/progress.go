package suites

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"k8s.io/klog/v2"
)

// ProgressReporter writes suite and case execution progress to an io.Writer.
type ProgressReporter struct {
	out         io.Writer
	runID       string
	totalSuites int
}

// NewProgressReporter creates a new ProgressReporter that writes to the given
// io.Writer.
func NewProgressReporter(out io.Writer, runID string, totalSuites int) *ProgressReporter {
	if out == nil {
		out = os.Stderr
	}

	return &ProgressReporter{
		out:         out,
		runID:       runID,
		totalSuites: totalSuites,
	}
}

// SuiteStart writes a message indicating that a test suite has started running.
// if klog verbosity is set to 1 or higher, it will log the message instead of
// the progress message.
func (p *ProgressReporter) SuiteStart(ctx context.Context, suiteName string, i int) {
	logv1 := klog.FromContext(ctx).V(1)
	logv1.Info("test suite started")

	if !logv1.Enabled() {
		if _, err := fmt.Fprintf(p.out, "[%d/%d] %s: running... (id=%s)\n", i, p.totalSuites, suiteName, p.runID); err != nil {
			klog.FromContext(ctx).Error(err, "failed to write suite started message")
		}
	}
}

// SuiteDone writes a message indicating that a test suite has finished running.
// if klog verbosity is set to 1 or higher, it will log the message instead of
// the progress message.
func (p *ProgressReporter) SuiteDone(ctx context.Context, suiteName string, i int, elapsed time.Duration) {
	logv1 := klog.FromContext(ctx).V(1)
	logv1.Info("test suite completed")

	if !logv1.Enabled() {
		if _, err := fmt.Fprintf(p.out, "[%d/%d] %s: finished (%s)\n", i, p.totalSuites, suiteName, elapsed); err != nil {
			klog.FromContext(ctx).Error(err, "failed to write suite finished message")
		}
	}
}

// CaseStart writes a message indicating that a test case has started running.
// if klog verbosity is set to 1 or higher, it will log the message instead of
// the progress message.
func (p *ProgressReporter) CaseStart(ctx context.Context, suiteName, caseName string) {
	logv1 := klog.FromContext(ctx).V(1)
	logv1.Info("test case started")

	if !logv1.Enabled() {
		if _, err := fmt.Fprintf(p.out, "\r\033[K[%s] %s: running...", suiteName, caseName); err != nil {
			klog.FromContext(ctx).Error(err, "failed to write case started message")
		}
	}
}

// CaseDone writes a message indicating that a test case has finished running,
// along with its result (pass/fail) and duration.
// if klog verbosity is set to 1 or higher, it will log the message instead of
// the progress message.
func (p *ProgressReporter) CaseDone(ctx context.Context, suiteName, caseName string, state CaseResultState, dur time.Duration) {
	logv1 := klog.FromContext(ctx).V(1)
	logv1.Info("test case completed", "result", state, "duration", dur.Round(time.Millisecond))

	if !logv1.Enabled() {
		var mark string
		switch state {
		case CaseResultStatePassed:
			mark = "✓"
		case CaseResultStateErrored:
			mark = "✗"
		case CaseResultStateSkipped:
			fallthrough
		default:
			mark = "!"
		}
		if _, err := fmt.Fprintf(p.out, "\r\033[K[%s] %s: %s (%s)\n", suiteName, caseName, mark, dur.Round(time.Millisecond)); err != nil {
			klog.FromContext(ctx).Error(err, "failed to write case finished message")
			return
		}
	}
}
