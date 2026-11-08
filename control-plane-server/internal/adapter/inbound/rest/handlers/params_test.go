package handlers

import (
	"errors"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestParseKey(t *testing.T) {
	for _, value := range []string{"", "k5", "k3VqzBxr7y2MabcdEfgHiw", "ünï-cødé"} {
		if key, err := parseKey(value); err != nil || key != value {
			t.Fatalf("parseKey(%q) = %q, %v, want it back", value, key, err)
		}
	}
	for _, value := range []string{"\x00", "a\x00b", "\xff", "caf\xe9"} {
		if _, err := parseKey(value); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("parseKey(%q) err = %v, want %v", value, err, domain.ErrNotFound)
		}
	}
}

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
