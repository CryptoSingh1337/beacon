package util

import "testing"

func TestClientNetwork(t *testing.T) {
	tests := []struct {
		ip   string
		want string
	}{
		{"203.0.113.7", "203.0.113.7"},
		{"2001:db8:1:2:3:4:5:6", "2001:db8:1:2::/64"},
		{"::ffff:203.0.113.7", "203.0.113.7"},
		{"fe80::1%eth0", "fe80::/64"},
		{"not-an-ip", "not-an-ip"},
	}
	for _, tt := range tests {
		if got := ClientNetwork(tt.ip); got != tt.want {
			t.Fatalf("ClientNetwork(%q) = %q, want %q", tt.ip, got, tt.want)
		}
	}
}
