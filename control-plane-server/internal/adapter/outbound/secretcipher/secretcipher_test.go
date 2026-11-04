package secretcipher

import (
	"encoding/base64"
	"strings"
	"testing"
)

var testKey = base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))

func TestSealOpen_RoundTrip(t *testing.T) {
	c, err := New(testKey)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	sealed := c.Seal("JBSWY3DPEHPK3PXP")
	if strings.Contains(sealed, "JBSWY3DPEHPK3PXP") {
		t.Fatalf("sealed %q holds the plaintext", sealed)
	}
	if again := c.Seal("JBSWY3DPEHPK3PXP"); again == sealed {
		t.Fatal("sealing twice gave the same output, want a new nonce each time")
	}
	plaintext, err := c.Open(sealed)
	if err != nil || plaintext != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("Open = %q, %v, want the plaintext", plaintext, err)
	}
}

func TestOpen_Rejects(t *testing.T) {
	c, _ := New(testKey)
	other, _ := New(base64.StdEncoding.EncodeToString([]byte("fedcba9876543210fedcba9876543210")))
	sealed := c.Seal("JBSWY3DPEHPK3PXP")
	raw, _ := base64.StdEncoding.DecodeString(sealed)
	raw[len(raw)-1] ^= 1
	tampered := base64.StdEncoding.EncodeToString(raw)

	tests := []struct {
		name   string
		cipher *Cipher
		sealed string
	}{
		{"other key", other, sealed},
		{"tampered", c, tampered},
		{"not base64", c, "not base64!"},
		{"too short", c, base64.StdEncoding.EncodeToString([]byte("short"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if plaintext, err := tt.cipher.Open(tt.sealed); err == nil {
				t.Fatalf("Open = %q, want an error", plaintext)
			}
		})
	}
}

func TestNew_InvalidKey(t *testing.T) {
	for _, key := range []string{"", "not base64!", base64.StdEncoding.EncodeToString([]byte("16-byte-key-0000"))} {
		if _, err := New(key); err == nil {
			t.Fatalf("New(%q) accepted the key", key)
		}
	}
}
