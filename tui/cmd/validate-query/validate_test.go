package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/ugurkocde/IntuneQL/internal/schema"
)

var testSchemaInstance *schema.Schema

func TestMain(m *testing.M) {
	s, err := schema.LoadSchema()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load schema: %v\n", err)
		os.Exit(1)
	}
	testSchemaInstance = s
	os.Exit(m.Run())
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name          string
		input         queryInput
		wantErrCount  int
		wantErrSubstr string // checked via strings.Contains on joined errors
	}{
		{
			name: "valid query with filter",
			input: queryInput{
				Resource:      "managedDevices",
				SelectedProps: []string{"deviceName"},
				Filters: []filterRow{
					{
						Property: "deviceName",
						Operator: "eq",
						Value:    filterValue{Raw: "'TestDevice'"},
					},
				},
				Top:        25,
				APIVersion: "beta",
			},
			wantErrCount: 0,
		},
		{
			name: "empty resource",
			input: queryInput{
				Resource: "",
			},
			wantErrCount:  1,
			wantErrSubstr: "required",
		},
		{
			name: "unknown resource",
			input: queryInput{
				Resource: "nonExistentResource",
			},
			wantErrCount:  1,
			wantErrSubstr: "not found",
		},
		{
			name: "non-existent property in selectedProps",
			input: queryInput{
				Resource:      "managedDevices",
				SelectedProps: []string{"fakeProperty"},
			},
			wantErrCount:  1,
			wantErrSubstr: "does not exist",
		},
		{
			name: "non-filterable property in filter",
			input: queryInput{
				Resource: "managedDevices",
				Filters: []filterRow{
					{
						Property: "model",
						Operator: "eq",
						Value:    filterValue{Raw: "'Surface'"},
					},
				},
			},
			wantErrCount:  1,
			wantErrSubstr: "not filterable",
		},
		{
			name: "invalid operator",
			input: queryInput{
				Resource: "managedDevices",
				Filters: []filterRow{
					{
						Property: "deviceName",
						Operator: "like",
						Value:    filterValue{Raw: "'test'"},
					},
				},
			},
			wantErrCount:  1,
			wantErrSubstr: "invalid operator",
		},
		{
			name: "invalid enum value",
			input: queryInput{
				Resource: "managedDevices",
				Filters: []filterRow{
					{
						Property: "complianceState",
						Operator: "eq",
						Value:    filterValue{Raw: "'bogusValue'"},
					},
				},
			},
			wantErrCount:  1,
			wantErrSubstr: "not a valid enum value",
		},
		{
			name: "top negative",
			input: queryInput{
				Resource: "managedDevices",
				Top:      -1,
			},
			wantErrCount:  1,
			wantErrSubstr: "top must be",
		},
		{
			name: "top exceeds max",
			input: queryInput{
				Resource: "managedDevices",
				Top:      1000,
			},
			wantErrCount:  1,
			wantErrSubstr: "top must be",
		},
		{
			name: "invalid apiVersion",
			input: queryInput{
				Resource:   "managedDevices",
				APIVersion: "v2.0",
			},
			wantErrCount:  1,
			wantErrSubstr: "apiVersion",
		},
		{
			name: "valid query with empty optional fields",
			input: queryInput{
				Resource: "managedDevices",
			},
			wantErrCount: 0,
		},
		{
			name: "multiple errors from different validations",
			input: queryInput{
				Resource:      "managedDevices",
				SelectedProps: []string{"fakeProperty"},
				Top:           -1,
				APIVersion:    "v2.0",
			},
			wantErrCount:  3,
			wantErrSubstr: "does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := validate(tt.input, testSchemaInstance)
			joined := strings.Join(errs, "; ")

			if len(errs) != tt.wantErrCount {
				t.Errorf("expected %d error(s), got %d: %s", tt.wantErrCount, len(errs), joined)
			}

			if tt.wantErrSubstr != "" && !strings.Contains(joined, tt.wantErrSubstr) {
				t.Errorf("expected error containing %q, got: %s", tt.wantErrSubstr, joined)
			}
		})
	}
}

func TestValidate_MultipleErrorsAccumulate(t *testing.T) {
	q := queryInput{
		Resource:      "managedDevices",
		SelectedProps: []string{"fakeProperty"},
		Filters: []filterRow{
			{
				Property: "model",
				Operator: "eq",
				Value:    filterValue{Raw: "'Surface'"},
			},
		},
		Top: -1,
	}
	errs := validate(q, testSchemaInstance)
	if len(errs) < 3 {
		t.Errorf("expected at least 3 errors (bad selectedProp, non-filterable filter, bad top), got %d: %s",
			len(errs), strings.Join(errs, "; "))
	}
}

func TestValidate_ValidEnumValue(t *testing.T) {
	q := queryInput{
		Resource: "managedDevices",
		Filters: []filterRow{
			{
				Property: "complianceState",
				Operator: "eq",
				Value:    filterValue{Raw: "'compliant'"},
			},
		},
	}
	errs := validate(q, testSchemaInstance)
	if len(errs) != 0 {
		t.Errorf("expected 0 errors for valid enum value, got %d: %s",
			len(errs), strings.Join(errs, "; "))
	}
}

func TestValidate_TopBoundaryValues(t *testing.T) {
	tests := []struct {
		name    string
		top     int
		wantErr bool
	}{
		{"top=0 is valid", 0, false},
		{"top=1 is valid", 1, false},
		{"top=999 is valid", 999, false},
		{"top=-1 is invalid", -1, true},
		{"top=1000 is invalid", 1000, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := queryInput{
				Resource: "managedDevices",
				Top:      tt.top,
			}
			errs := validate(q, testSchemaInstance)
			hasTopErr := false
			for _, e := range errs {
				if strings.Contains(e, "top must be") {
					hasTopErr = true
					break
				}
			}
			if tt.wantErr && !hasTopErr {
				t.Errorf("expected top error for top=%d, got none", tt.top)
			}
			if !tt.wantErr && hasTopErr {
				t.Errorf("did not expect top error for top=%d, but got one", tt.top)
			}
		})
	}
}
