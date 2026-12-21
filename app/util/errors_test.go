//go:build test_all || !func_test

package util_test

import (
	"strings"
	"testing"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/util"
)

var (
	errRoot = errors.New("root")
	errA    = errors.New("a")
	errB    = errors.New("b")
)

func TestErrorDetailAndMerge(t *testing.T) {
	t.Parallel()

	wrapped := errors.Wrap(errRoot, "wrap")

	detail := util.GetErrorDetail(wrapped, true)
	if detail == nil || detail.Message != "wrap: root" || len(detail.Stack) == 0 {
		t.Fatalf("expected wrapped message and stack, got %+v", detail)
	}
	for detail.Cause != nil {
		detail = detail.Cause
	}
	if detail.Message != errRoot.Error() {
		t.Fatalf("expected wrapped cause, got %+v", detail)
	}

	if util.ErrorMerge(nil, nil) != nil {
		t.Fatalf("expected nil error merge to return nil")
	}

	merged := util.ErrorMerge(nil, errRoot, nil)
	if !errors.Is(merged, errRoot) {
		t.Fatalf("expected single error merge to return original")
	}

	err := util.ErrorMerge(errA, errB)
	if err == nil || !strings.Contains(err.Error(), "a") || !strings.Contains(err.Error(), "b") {
		t.Fatalf("unexpected merged error: %v", err)
	}
}
