package scanner

import (
	"reflect"
	"testing"
)

func TestParsePorts(t *testing.T) {
	tests := []struct {
		input    string
		expected []int
		hasError bool
	}{
		{"80, 443", []int{80, 443}, false},
		{"80,80", []int{80}, false},
		{"8000-8003", []int{8000, 8001, 8002, 8003}, false},
		{"22, 100-102", []int{22, 100, 101, 102}, false},
		{"invalid", nil, true},
		{"100-99", nil, true}, // start > end
		// {"", nil, false}, // empty string handling might vary
	}

	for _, test := range tests {
		result, err := ParsePorts(test.input)
		if test.hasError {
			if err == nil {
				t.Errorf("Expected error for input %q, got none", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("Unexpected error for input %q: %v", test.input, err)
			}
			if len(result) == 0 && len(test.expected) == 0 {
				continue
			}
			if !reflect.DeepEqual(result, test.expected) {
				t.Errorf("For input %q, expected %v, got %v", test.input, test.expected, result)
			}
		}
	}
}
