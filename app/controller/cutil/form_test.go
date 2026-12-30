package cutil_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"projectforge.dev/projectforge/app/controller/cutil"
)

const testIDKey = "id"

func newRequest(method string, target string, body io.Reader) *http.Request {
	return httptest.NewRequestWithContext(context.Background(), method, target, body)
}

func TestParseFormJSON(t *testing.T) {
	t.Parallel()
	req := newRequest(http.MethodPost, "http://example.com", strings.NewReader(`{"a":"b"}`))
	req.Header.Set(cutil.HeaderContentType, "application/json")

	m, err := cutil.ParseForm(req, []byte(`{"a":"b"}`))
	if err != nil {
		t.Fatalf("ParseForm returned error: %v", err)
	}
	if m.GetStringOpt("a") != "b" {
		t.Fatalf("ParseForm returned [%v]", m)
	}
}

func TestParseFormAsMapsJSONArray(t *testing.T) {
	t.Parallel()
	body := `[{"a":1},{"a":2}]`
	req := newRequest(http.MethodPost, "http://example.com", strings.NewReader(body))
	req.Header.Set(cutil.HeaderContentType, "application/json")

	m, err := cutil.ParseFormAsMaps(req, []byte(body))
	if err != nil {
		t.Fatalf("ParseFormAsMaps returned error: %v", err)
	}
	if len(m) != 2 {
		t.Fatalf("ParseFormAsMaps returned %d maps", len(m))
	}
}

func TestParseFormHTTPFallback(t *testing.T) {
	t.Parallel()
	body := "a=1&b=two"
	req := newRequest(http.MethodPost, "http://example.com", strings.NewReader(body))
	req.Header.Set(cutil.HeaderContentType, "application/x-www-form-urlencoded")

	m, err := cutil.ParseForm(req, []byte(body))
	if err != nil {
		t.Fatalf("ParseForm returned error: %v", err)
	}
	if m.GetStringOpt("a") != "1" || m.GetStringOpt("b") != "two" {
		t.Fatalf("ParseForm returned [%v]", m)
	}
}

func TestCleanID(t *testing.T) {
	t.Parallel()
	if got := cutil.CleanID("key", "id"); got != testIDKey {
		t.Fatalf("CleanID returned [%v]", got)
	}
	if got := cutil.CleanID("key", ""); !strings.HasPrefix(got, "key-") {
		t.Fatalf("CleanID returned [%v]", got)
	}
}
