//go:build test_all || !func_test

package search_test

import (
	"testing"

	"projectforge.dev/projectforge/app/lib/search"
)

const (
	testFoo             = "foo"
	testEmptyQuery      = "empty query"
	queryWords          = "foo bar baz"
	testBar             = "bar"
	testBaz             = "baz"
	testWithKeyedParams = "with keyed params"
	queryWithType       = "foo type:bar baz"
	testNoKeyedParams   = "no keyed params"
	queryFilters        = "type:bar status:active"
	testType            = "type"
)

func TestParams_String(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		q        string
		expected string
	}{
		{name: "simple query", q: testFoo, expected: testFoo},
		{name: testEmptyQuery, q: "", expected: ""},
		{name: "query with spaces", q: queryWords, expected: queryWords},
	}
	for _, tc := range cases {
		c := tc
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			p := &search.Params{Q: c.q}
			if res := p.String(); res != c.expected {
				t.Errorf("String() = %q, expected %q", res, c.expected)
			}
		})
	}
}

func TestParams_Parts(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		q        string
		expected []string
	}{
		{name: "single word", q: testFoo, expected: []string{testFoo}},
		{name: "multiple words", q: queryWords, expected: []string{testFoo, testBar, testBaz}},
		{name: "extra spaces", q: "  foo   bar  ", expected: []string{testFoo, testBar}},
		{name: testEmptyQuery, q: "", expected: []string{}},
		{name: testWithKeyedParams, q: queryWithType, expected: []string{testFoo, "type:bar", testBaz}},
	}
	for _, tc := range cases {
		c := tc
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			p := &search.Params{Q: c.q}
			res := p.Parts()
			if len(res) != len(c.expected) {
				t.Errorf("Parts() returned %d items, expected %d: %v", len(res), len(c.expected), res)
				return
			}
			for i, v := range res {
				if v != c.expected[i] {
					t.Errorf("Parts()[%d] = %q, expected %q", i, v, c.expected[i])
				}
			}
		})
	}
}

func TestParams_General(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		q        string
		expected []string
	}{
		{name: testNoKeyedParams, q: queryWords, expected: []string{testFoo, testBar, testBaz}},
		{name: testWithKeyedParams, q: queryWithType, expected: []string{testFoo, testBaz}},
		{name: "only keyed params", q: queryFilters, expected: []string{}},
		{name: testEmptyQuery, q: "", expected: []string{}},
		{name: "mixed with multiple colons", q: "foo url:http://example.com bar", expected: []string{testFoo, testBar}},
	}
	for _, tc := range cases {
		c := tc
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			p := &search.Params{Q: c.q}
			res := p.General()
			if len(res) != len(c.expected) {
				t.Errorf("General() returned %d items, expected %d: %v", len(res), len(c.expected), res)
				return
			}
			for i, v := range res {
				if v != c.expected[i] {
					t.Errorf("General()[%d] = %q, expected %q", i, v, c.expected[i])
				}
			}
		})
	}
}

func TestParams_Keyed(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		q        string
		expected map[string]string
	}{
		{name: testNoKeyedParams, q: queryWords, expected: map[string]string{}},
		{name: "single keyed param", q: queryWithType, expected: map[string]string{testType: testBar}},
		{name: "multiple keyed params", q: queryFilters, expected: map[string]string{testType: testBar, "status": "active"}},
		{name: testEmptyQuery, q: "", expected: map[string]string{}},
		{name: "keyed with url value", q: "url:http://example.com", expected: map[string]string{"url": "http://example.com"}},
	}
	for _, tc := range cases {
		c := tc
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			p := &search.Params{Q: c.q}
			res := p.Keyed()
			if len(res) != len(c.expected) {
				t.Errorf("Keyed() returned %d items, expected %d: %v", len(res), len(c.expected), res)
				return
			}
			for k, v := range c.expected {
				if res[k] != v {
					t.Errorf("Keyed()[%q] = %q, expected %q", k, res[k], v)
				}
			}
		})
	}
}
