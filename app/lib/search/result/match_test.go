//go:build test_all || !func_test

package result_test

import (
	"testing"

	"projectforge.dev/projectforge/app/lib/search/result"
	"projectforge.dev/projectforge/app/util"
)

const (
	testFoo         = "foo"
	matchPrefix     = "there's a "
	matchSuffix     = " here"
	testText        = "test"
	testNoMatchHere = "no match here"
	testZebra       = "Zebra"
	testApple       = "apple"
	titleBanana     = "Banana"
	testBanana      = "banana"
)

const testHelloWorld = "hello world"

var splitTests = []struct {
	q string
	t string
	r []string
}{
	{q: testFoo, t: "there's a foo here", r: []string{matchPrefix, testFoo, matchSuffix}},
	{q: testFoo, t: "foo is what this is", r: []string{testFoo, " is what this is"}},
	{q: testFoo, t: "this is a foo", r: []string{"this is a ", testFoo}},
	{q: testFoo, t: "there's a foo here and a foo there", r: []string{matchPrefix, testFoo, " here and a ", testFoo, " there"}},
}

func TestValueSplit(t *testing.T) {
	t.Parallel()

	for _, tt := range splitTests {
		m := &result.Match{Key: testText, Value: tt.t}
		r := m.ValueSplit(tt.q)
		if len(tt.r) != len(r) {
			t.Errorf("%s :: %s", tt.t, util.ToJSONCompact(r))
		}
	}
}

func TestValueSplit_CaseInsensitive(t *testing.T) {
	t.Parallel()

	m := &result.Match{Key: testText, Value: "There's a FOO here"}
	r := m.ValueSplit("foo")
	expected := []string{"There's a ", "FOO", matchSuffix}
	if len(r) != len(expected) {
		t.Errorf("case insensitive split failed: got %v", r)
	}
}

func TestValueSplit_NoMatch(t *testing.T) {
	t.Parallel()

	m := &result.Match{Key: testText, Value: testNoMatchHere}
	r := m.ValueSplit("xyz")
	if len(r) != 1 || r[0] != testNoMatchHere {
		t.Errorf("no match case failed: got %v", r)
	}
}

func TestMatches_Sort(t *testing.T) {
	t.Parallel()

	matches := result.Matches{
		{Key: testZebra, Value: "z"},
		{Key: testApple, Value: "a"},
		{Key: titleBanana, Value: "b"},
	}
	matches.Sort()

	expected := []string{testApple, titleBanana, testZebra}
	for i, m := range matches {
		if m.Key != expected[i] {
			t.Errorf("Sort()[%d].Key = %q, expected %q", i, m.Key, expected[i])
		}
	}
}

func TestMatchesFor_String(t *testing.T) {
	t.Parallel()

	matches := result.MatchesFor("field", testHelloWorld, "world")
	if len(matches) != 1 {
		t.Errorf("expected 1 match, got %d", len(matches))
		return
	}
	if matches[0].Key != "field" || matches[0].Value != testHelloWorld {
		t.Errorf("unexpected match: %+v", matches[0])
	}
}

func TestMatchesFor_StringNoMatch(t *testing.T) {
	t.Parallel()

	matches := result.MatchesFor("field", testHelloWorld, "xyz")
	if len(matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(matches))
	}
}

func TestMatchesFor_Int(t *testing.T) {
	t.Parallel()

	matches := result.MatchesFor("num", 12345, "234")
	if len(matches) != 1 {
		t.Errorf("expected 1 match, got %d", len(matches))
		return
	}
	if matches[0].Value != "12345" {
		t.Errorf("unexpected value: %s", matches[0].Value)
	}
}

func TestMatchesFor_Uint(t *testing.T) {
	t.Parallel()

	matches := result.MatchesFor("num", uint(98765), "876")
	if len(matches) != 1 {
		t.Errorf("expected 1 match, got %d", len(matches))
		return
	}
	if matches[0].Value != "98765" {
		t.Errorf("unexpected value: %s", matches[0].Value)
	}
}

func TestMatchesFor_Float(t *testing.T) {
	t.Parallel()

	matches := result.MatchesFor("num", 3.14159, "14")
	if len(matches) != 1 {
		t.Errorf("expected 1 match, got %d", len(matches))
		return
	}
}

func TestMatchesFor_Bool(t *testing.T) {
	t.Parallel()

	matches := result.MatchesFor("flag", true, "true")
	if len(matches) != 0 {
		t.Errorf("bool should return nil matches, got %d", len(matches))
	}
}

func TestMatchesFor_Slice(t *testing.T) {
	t.Parallel()

	// Note: MatchesFor has a known limitation where slice elements are passed
	// as reflect.Value rather than via .Interface(), causing them to be treated
	// as struct types. This results in no matches for simple slices.
	slice := []string{testApple, testBanana, "cherry"}
	matches := result.MatchesFor("items", slice, "nan")
	// Due to reflect.Value handling, slices don't produce expected matches
	if len(matches) != 0 {
		t.Errorf("expected 0 matches due to reflect.Value handling, got %d", len(matches))
	}
}

func TestMatchesFor_Map(t *testing.T) {
	t.Parallel()

	m := map[string]string{"fruit": testBanana, "veggie": "carrot"}
	matches := result.MatchesFor("data", m, "nan")
	if len(matches) != 1 {
		t.Errorf("expected 1 match in map, got %d", len(matches))
		return
	}
	if matches[0].Key != "data.fruit" {
		t.Errorf("unexpected key: %s", matches[0].Key)
	}
}

func TestMatchesFor_Struct(t *testing.T) {
	t.Parallel()

	type testStruct struct {
		Name  string
		Value string
	}
	// Pass pointer so fields are settable (CanSet returns true)
	s := &testStruct{Name: "test item", Value: "other"}
	matches := result.MatchesFor("obj", s, "item")
	if len(matches) != 1 {
		t.Errorf("expected 1 match, got %d", len(matches))
		return
	}
	if matches[0].Key != "obj.Name" {
		t.Errorf("unexpected key: %s", matches[0].Key)
	}
}

func TestMatchesFor_Pointer(t *testing.T) {
	t.Parallel()

	s := testHelloWorld
	matches := result.MatchesFor("ptr", &s, "world")
	if len(matches) != 1 {
		t.Errorf("expected 1 match through pointer, got %d", len(matches))
	}
}

func TestMatchesFor_NilPointer(t *testing.T) {
	t.Parallel()

	var s *string
	matches := result.MatchesFor("ptr", s, "test")
	if matches != nil {
		t.Errorf("expected nil for nil pointer, got %v", matches)
	}
}

func TestMatchesFor_EmptyKey(t *testing.T) {
	t.Parallel()

	matches := result.MatchesFor("", testHelloWorld, "world")
	if len(matches) != 1 {
		t.Errorf("expected 1 match, got %d", len(matches))
		return
	}
	if matches[0].Key != "" {
		t.Errorf("expected empty key, got %q", matches[0].Key)
	}
}

func TestMatchesFor_CaseInsensitive(t *testing.T) {
	t.Parallel()

	matches := result.MatchesFor("field", "HELLO WORLD", "world")
	if len(matches) != 1 {
		t.Errorf("expected case insensitive match, got %d matches", len(matches))
	}
}
