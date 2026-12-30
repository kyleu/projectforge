//go:build test_all || !func_test

package util_test

import (
	"testing"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/util"
)

const (
	testUpperID    = "ID"
	testProper     = "proper"
	testSnake      = "snake"
	testCamel      = "camel"
	testBigXMLBlob = "bigXMLBlob"
	testNormalArgs = "normal args"
	testFoo        = "foo"
	equalSize      = "nothing to pad, size is equal to input len"
	sampleRussian  = "привет"
	smallerSize    = "nothing to pad, size is smaller than input len"
	negativeSize   = "negative size, input is left intact"
	testEmptyInput = "empty input"
	sampleWide     = "界界界"
)

type StringTest struct {
	TestValue string
	Expected  string
	Type      string
}

func (t *StringTest) Test() error {
	var res string
	switch t.Type {
	case testProper:
		res = util.StringToProper(t.TestValue)
	case testSnake:
		res = util.StringToSnake(t.TestValue)
	case testCamel:
		res = util.StringToCamel(t.TestValue)
	default:
		res = util.StringToTitle(t.TestValue)
	}
	if res != t.Expected {
		return errors.Errorf("StringToTitle returned [%s], not expected [%s]", res, t.Expected)
	}
	return nil
}

var titleTests = []*StringTest{
	{TestValue: "SimpleProperCase", Expected: "Simple Proper Case"},
	{TestValue: "CSVFilesAreCoolButTXTRules", Expected: "CSV Files Are Cool But TXT Rules"},
	{TestValue: "MediaTypes", Expected: "Media Types"},
	{TestValue: testUpperID, Expected: testUpperID},
	{TestValue: "Id", Expected: testUpperID},
	{TestValue: testIDKey, Expected: testUpperID},
	{TestValue: testBigXMLBlob, Expected: "Big XML Blob"},
	{TestValue: testBigXMLBlob, Expected: "BigXMLBlob", Type: testProper},
	{TestValue: testBigXMLBlob, Expected: "big_xml_blob", Type: testSnake},
	{TestValue: testBigXMLBlob, Expected: testBigXMLBlob, Type: testCamel},
	// {TestValue: "bigBlobXMLs", Expected: "big_blob_xmls", Type: "snake"},
	// {TestValue: "SetOfIDs", Expected: "Set of IDs"},
	// {TestValue: "Set Of IDs", Expected: "set_of_ids", Type: "snake"},
}

func TestToTitle(t *testing.T) {
	t.Parallel()
	_ = util.InitAcronyms()
	for _, test := range titleTests {
		err := test.Test()
		if err != nil {
			t.Error(errors.Wrapf(err, "test [%s] failed [%s] check", test.TestValue, test.Type))
		}
	}
}

func TestSubstringBetween(t *testing.T) {
	t.Parallel()
	test := func(s string, l string, r string, expected string) {
		if res := util.StringSubstringBetween(s, l, r); res != expected {
			t.Errorf("invalid result for substring [%s] between [%s] and [%s]: %s", s, l, r, res)
		}
	}
	test("abc", "a", "c", "b")
	test("looooooongassstring", "looooooong", "string", "ass")
	test("thishasstuffinthemiddle", "has", "the", "stuffin")
	test("missingprefix", "invalid", "prefix", "")
	test("missingsuffix", "missing", "invalid", "suffix")
}

func TestReplaceBetween(t *testing.T) {
	t.Parallel()
	test := func(s string, l string, r string, replacement string, expected string) {
		res, err := util.StringReplaceBetween(s, l, r, replacement)
		if err != nil {
			t.Error(err)
		}
		if res != expected {
			t.Errorf("invalid result for substring [%s] between [%s] and [%s]: %s", s, l, r, res)
		}
	}
	test("abc", "a", "c", "x", "axc")
	test("ApplePearKiwi", "Apple", "Kiwi", "Strawberry", "AppleStrawberryKiwi")
	test("thishasstuffinthemiddle", "has", "the", "thingsin", "thishasthingsinthemiddle")
}

type StringArgs struct {
	Input string
	Size  int
	Chr   rune
}

func TestPadRight(t *testing.T) {
	t.Parallel()
	cases := []struct {
		Name     string
		Args     StringArgs
		Expected string
	}{
		{Name: testNormalArgs, Args: StringArgs{Input: testFoo, Size: 5, Chr: '界'}, Expected: "foo界界"},
		{Name: equalSize, Args: StringArgs{Input: sampleRussian, Size: 6, Chr: '界'}, Expected: sampleRussian},
		{Name: smallerSize, Args: StringArgs{Input: sampleRussian, Size: 4, Chr: '界'}, Expected: sampleRussian},
		{Name: negativeSize, Args: StringArgs{Input: sampleRussian, Size: -10, Chr: '界'}, Expected: sampleRussian},
		{Name: testEmptyInput, Args: StringArgs{Input: "", Size: 3, Chr: '界'}, Expected: sampleWide},
	}
	for _, tCase := range cases {
		c := tCase
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			res := util.StringPadRight(c.Args.Input, c.Args.Size, c.Args.Chr)
			if res != c.Expected {
				t.Errorf("unexpected result %s, expected %s", res, c.Expected)
			}
		})
	}
}

func TestPadLeft(t *testing.T) {
	t.Parallel()
	cases := []struct {
		Name     string
		Args     StringArgs
		Expected string
	}{
		{Name: testNormalArgs, Args: StringArgs{Input: testFoo, Size: 5, Chr: '界'}, Expected: "界界foo"},
		{Name: equalSize, Args: StringArgs{Input: sampleRussian, Size: 6, Chr: '界'}, Expected: sampleRussian},
		{Name: smallerSize, Args: StringArgs{Input: sampleRussian, Size: 4, Chr: '界'}, Expected: sampleRussian},
		{Name: negativeSize, Args: StringArgs{Input: sampleRussian, Size: -10, Chr: '界'}, Expected: sampleRussian},
		{Name: testEmptyInput, Args: StringArgs{Input: "", Size: 3, Chr: '界'}, Expected: sampleWide},
	}
	for _, tCase := range cases {
		c := tCase
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			res := util.StringPadLeft(c.Args.Input, c.Args.Size, c.Args.Chr)
			if res != c.Expected {
				t.Errorf("unexpected result %s, expected %s", res, c.Expected)
			}
		})
	}
}
