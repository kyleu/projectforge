package util_test

import (
	"testing"

	"projectforge.dev/projectforge/app/util"
)

const (
	testCat          = "cat"
	testCats         = "cats"
	testDog          = "dog"
	testDogs         = "dogs"
	testChild        = "child"
	testChildren     = "children"
	testGoose        = "goose"
	testGeese        = "geese"
	testMan          = "man"
	testMen          = "men"
	upperClass       = "CLASS"
	pluralUpperClass = "CLASSes"
	testOx           = "ox"
	testOxen         = "oxen"
	testAs           = "as"
)

//nolint:paralleltest
func TestStringToPlural(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{testCat, testCats},
		{testDog, testDogs},
		{testChild, testChildren},
		{testGoose, testGeese},
		{testMan, testMen},
		{upperClass, pluralUpperClass},
		{"BUS", "BUSes"},
		{"PASS", "PASSes"},
		{testOx, testOxen},
		{"a", testAs},
	}

	for _, tt := range tests {
		x := tt
		result := util.StringToPlural(x.input)
		if result != x.expected {
			t.Errorf("StringToPlural(%s) = %s; expected %s", x.input, result, x.expected)
		}
	}
}

//nolint:paralleltest
func TestStringToSingular(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{testCats, testCat},
		{testDogs, testDog},
		{testChildren, testChild},
		{testGeese, testGoose},
		{testMen, testMan},
		{"classes", "class"},
		{testOxen, testOx},
		{testAs, "a"},
	}

	for _, tt := range tests {
		x := tt
		result := util.StringToSingular(x.input)
		if result != x.expected {
			t.Errorf("StringToSingular(%s) = %s; expected %s", x.input, result, x.expected)
		}
	}
}

//nolint:paralleltest
func TestStringForms(t *testing.T) {
	tests := []struct {
		input          string
		expectedSing   string
		expectedPlural string
	}{
		{testCat, testCat, testCats},
		{testDogs, testDog, testDogs},
		{testChildren, testChild, testChildren},
		{testGeese, testGoose, testGeese},
		{upperClass, upperClass, pluralUpperClass},
	}

	for _, tt := range tests {
		x := tt
		singResult, pluralResult := util.StringForms(x.input)
		if singResult != x.expectedSing || pluralResult != x.expectedPlural {
			t.Errorf("StringForms(%s) = (%s, %s); expected (%s, %s)", x.input, singResult, pluralResult, x.expectedSing, x.expectedPlural)
		}
	}
}

//nolint:paralleltest
func TestStringPlural(t *testing.T) {
	tests := []struct {
		count    int
		input    string
		expected string
	}{
		{1, testCat, "1 cat"},
		{2, testDog, "2 dogs"},
		{0, testChild, "0 children"},
		{-1, testGoose, "-1 goose"},
		{5, testMan, "5 men"},
		{3, upperClass, "3 CLASSes"},
	}

	for _, tt := range tests {
		x := tt
		result := util.StringPlural(x.count, x.input)
		if result != x.expected {
			t.Errorf("StringPlural(%d, %s) = %s; expected %s", x.count, x.input, result, x.expected)
		}
	}
}
