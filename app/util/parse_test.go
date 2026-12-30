package util_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"projectforge.dev/projectforge/app/util"
)

const (
	testText                 = "test"
	testNilWithAllowEmpty    = "nil with allowEmpty"
	testNilWithoutAllowEmpty = "nil without allowEmpty"
	testValidString          = "valid string"
	testInvalidString        = "invalid string"
	testNotAUuid             = "not-a-uuid"
)

type parseTest[T any] struct {
	name       string
	input      any
	path       string
	allowEmpty bool
	want       T
	wantErr    bool
}

func TestParseBool(t *testing.T) {
	t.Parallel()
	tests := []parseTest[bool]{
		{"valid bool true", true, testText, false, true, false},
		{"valid bool false", false, testText, false, false, false},
		{"valid string true", trueText, testText, false, true, false},
		{"valid string false", "false", testText, false, false, false},
		{testNilWithAllowEmpty, nil, testText, true, false, false},
		{testNilWithoutAllowEmpty, nil, testText, false, false, true},
		{"invalid type", 123, testText, false, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := util.ParseBool(tt.input, tt.path, tt.allowEmpty)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseBool() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseBool() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseInt64(t *testing.T) {
	t.Parallel()
	tests := []parseTest[int64]{
		{"valid int", 42, testText, false, 42, false},
		{"valid int32", int32(42), testText, false, 42, false},
		{"valid int64", int64(42), testText, false, 42, false},
		{"valid float64", 42.0, testText, false, 42, false},
		{testValidString, test42, testText, false, 42, false},
		{testInvalidString, "not a number", testText, false, 0, true},
		{testNilWithAllowEmpty, nil, testText, true, 0, false},
		{testNilWithoutAllowEmpty, nil, testText, false, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := util.ParseInt64(tt.input, tt.path, tt.allowEmpty)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseInt64() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseInt64() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseTime(t *testing.T) {
	t.Parallel()
	now := util.TimeCurrent()
	tests := []parseTest[*time.Time]{
		{"valid time", now, testText, false, &now, false},
		{"valid pointer", &now, testText, false, &now, false},
		{testInvalidString, "not a time", testText, false, nil, true},
		{testNilWithAllowEmpty, nil, testText, true, nil, false},
		{testNilWithoutAllowEmpty, nil, testText, false, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := util.ParseTime(tt.input, tt.path, tt.allowEmpty)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseTime() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != nil && tt.want != nil {
				if !got.Equal(*tt.want) {
					t.Errorf("ParseTime() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestParseUUID(t *testing.T) {
	t.Parallel()
	validUUID := uuid.New()
	tests := []parseTest[*uuid.UUID]{
		{"valid UUID", validUUID, testText, false, &validUUID, false},
		{"valid UUID pointer", &validUUID, testText, false, &validUUID, false},
		{testValidString, validUUID.String(), testText, false, &validUUID, false},
		{testInvalidString, testNotAUuid, testText, false, nil, true},
		{testNilWithAllowEmpty, nil, testText, true, nil, false},
		{testNilWithoutAllowEmpty, nil, testText, false, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := util.ParseUUID(tt.input, tt.path, tt.allowEmpty)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseUUID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != nil && tt.want != nil {
				if *got != *tt.want {
					t.Errorf("ParseUUID() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestParseMap(t *testing.T) {
	t.Parallel()
	validMap := util.ValueMap{"key": testValue}
	tests := []parseTest[util.ValueMap]{
		{"valid map", validMap, testText, false, validMap, false},
		{"empty map not allowed", util.ValueMap{}, testText, false, nil, true},
		{"empty map allowed", util.ValueMap{}, testText, true, util.ValueMap{}, false},
		{"valid JSON string", `{"key":"value"}`, testText, false, validMap, false},
		{"invalid JSON string", "not-json", testText, false, nil, true},
		{testNilWithAllowEmpty, nil, testText, true, nil, false},
		{testNilWithoutAllowEmpty, nil, testText, false, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := util.ParseMap(tt.input, tt.path, tt.allowEmpty)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseMap() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if len(got) != len(tt.want) {
					t.Errorf("ParseMap() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}
