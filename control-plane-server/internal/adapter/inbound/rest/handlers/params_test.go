package handlers

import "testing"

func TestParseId(t *testing.T) {
	tests := []struct {
		value string
		want  uint64
		ok    bool
	}{
		{"1", 1, true},
		{"9223372036854775807", 9223372036854775807, true},
		{"9223372036854775808", 0, false},
		{"18446744073709551615", 0, false},
		{"0", 0, false},
		{"-1", 0, false},
		{"x", 0, false},
	}
	for _, tt := range tests {
		id, err := parseId(tt.value, "flagId")
		if (err == nil) != tt.ok || id != tt.want {
			t.Fatalf("parseId(%q) = %d, %v, want %d and ok %v", tt.value, id, err, tt.want, tt.ok)
		}
	}
}

func TestCheckBodyIds(t *testing.T) {
	tests := []struct {
		ids []uint64
		ok  bool
	}{
		{nil, true},
		{[]uint64{1, 9223372036854775807}, true},
		{[]uint64{1, 9223372036854775808}, false},
		{[]uint64{18446744073709551615}, false},
	}
	for _, tt := range tests {
		if err := checkBodyIds("role_ids", tt.ids...); (err == nil) != tt.ok {
			t.Fatalf("checkBodyIds(%v) = %v, want ok %v", tt.ids, err, tt.ok)
		}
	}
}
