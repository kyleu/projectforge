//go:build test_all || !func_test

package util_test

import (
	"testing"

	"projectforge.dev/projectforge/app/util"
)

const (
	testSimpleCamelCase = "simple camelCase"
	sampleCamel         = "helloWorld"
	testHw              = "hw"
	testPascalCase      = "PascalCase"
	samplePascal        = "HelloWorld"
	testSnakeCase       = "snake_case"
	sampleSnake         = "hello_world"
	sampleKebab         = "hello-world"
	testSingleWord      = "single word"
	testWithSpaces      = "with spaces"
	sampleWords         = "hello world"
)

func TestStringToInitials(t *testing.T) {
	t.Parallel()
	_ = util.InitAcronyms()

	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{name: testSimpleCamelCase, input: sampleCamel, expected: testHw},
		{name: testPascalCase, input: samplePascal, expected: testHw},
		{name: testSnakeCase, input: sampleSnake, expected: testHw},
		{name: "kebab-case", input: sampleKebab, expected: testHw},
		{name: testSingleWord, input: testHello, expected: "h"},
		{name: "three words", input: "helloWorldTest", expected: "hwt"},
		{name: testWithSpaces, input: sampleWords, expected: testHw},
	}

	for _, tc := range cases {
		c := tc
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			result := util.StringToInitials(c.input)
			if result != c.expected {
				t.Errorf("StringToInitials(%s) = %s, expected %s", c.input, result, c.expected)
			}
		})
	}
}

func TestStringToKebab(t *testing.T) {
	t.Parallel()
	_ = util.InitAcronyms()

	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{name: testSimpleCamelCase, input: sampleCamel, expected: sampleKebab},
		{name: testPascalCase, input: samplePascal, expected: sampleKebab},
		{name: testSnakeCase, input: sampleSnake, expected: sampleKebab},
		{name: testSingleWord, input: testHello, expected: testHello},
		{name: testWithSpaces, input: sampleWords, expected: sampleKebab},
		{name: "with acronym", input: "parseJSONData", expected: "parse-json-data"},
		{name: "multiple caps", input: "XMLParser", expected: "xml-parser"},
	}

	for _, tc := range cases {
		c := tc
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			result := util.StringToKebab(c.input)
			if result != c.expected {
				t.Errorf("StringToKebab(%s) = %s, expected %s", c.input, result, c.expected)
			}
		})
	}
}

func TestStringCasingEdgeCases(t *testing.T) {
	t.Parallel()
	_ = util.InitAcronyms()

	t.Run("empty string", func(t *testing.T) {
		t.Parallel()
		if result := util.StringToSnake(""); result != "" {
			t.Errorf("expected empty string, got %s", result)
		}
		if result := util.StringToKebab(""); result != "" {
			t.Errorf("expected empty string, got %s", result)
		}
		if result := util.StringToCamel(""); result != "" {
			t.Errorf("expected empty string, got %s", result)
		}
		if result := util.StringToProper(""); result != "" {
			t.Errorf("expected empty string, got %s", result)
		}
	})

	t.Run("whitespace only", func(t *testing.T) {
		t.Parallel()
		if result := util.StringToSnake("   "); result != "" {
			t.Errorf("expected empty string, got %s", result)
		}
	})

	t.Run("numbers in string", func(t *testing.T) {
		t.Parallel()
		result := util.StringToSnake("test123Value")
		if result != "test_123_value" {
			t.Errorf("expected 'test_123_value', got %s", result)
		}
	})
}
