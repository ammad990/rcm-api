package workflows

import "testing"

func TestConvertDateStringToTimestamp(t *testing.T) {
	tests := []struct {
		date   string
		format string
		want   float64
	}{
		{"1/2/2006 15:04", "1/2/2006 15:04", 38719.62777777778},
		{"01/02/2006", "01/02/2006", 38719},
		{"", "1/2/2006", 0},
		{"bad", "1/2/2006", 0},
	}
	for _, tt := range tests {
		got := ConvertDateStringToTimestamp(tt.date, tt.format)
		if got != tt.want {
			t.Errorf("ConvertDateStringToTimestamp(%q, %q) = %v, want %v", tt.date, tt.format, got, tt.want)
		}
	}
}
