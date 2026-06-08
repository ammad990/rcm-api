package misc

import (
	"reflect"
	"testing"
	"time"
)

func TestGenerateLast24Months(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name  string
		count int
	}{
		{"ZeroCount", 0},
		{"Count3", 3},
		{"Count12", 12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateLast24Months(tt.count)

			expected := make([]string, tt.count)
			for i := 0; i < tt.count; i++ {
				expected[i] = now.AddDate(0, -i, 0).Format("Jan`06")
			}

			if !reflect.DeepEqual(got, expected) {
				t.Errorf("generateLast24Months(%d) =\n got: %v\nwant: %v",
					tt.count, got, expected)
			}
		})
	}
}

func TestRemoveByValue(t *testing.T) {
	tests := []struct {
		name     string
		slice    []string
		value    string
		expected []string
	}{
		{
			name:     "remove from beginning",
			slice:    []string{"a", "b", "c"},
			value:    "a",
			expected: []string{"b", "c"},
		},
		{
			name:     "remove from middle",
			slice:    []string{"a", "b", "c"},
			value:    "b",
			expected: []string{"a", "c"},
		},
		{
			name:     "remove from end",
			slice:    []string{"a", "b", "c"},
			value:    "c",
			expected: []string{"a", "b"},
		},
		{
			name:     "value not present",
			slice:    []string{"a", "b", "c"},
			value:    "d",
			expected: []string{"a", "b", "c"},
		},
		{
			name:     "multiple occurrences",
			slice:    []string{"a", "b", "a", "c"},
			value:    "a",
			expected: []string{"b", "a", "c"},
		},
		{
			name:     "empty slice",
			slice:    []string{},
			value:    "a",
			expected: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := RemoveByValue(tc.slice, tc.value)
			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("%s: expected %v, got %v", tc.name, tc.expected, result)
			}
		})
	}
}

