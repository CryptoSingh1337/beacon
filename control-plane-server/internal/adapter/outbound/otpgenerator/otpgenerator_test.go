package otpgenerator

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"net/url"
	"strings"
	"testing"
	"time"
)

const rfcSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestValidate_RfcVectors(t *testing.T) {
	tests := []struct {
		unix int64
		code string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
		{20000000000, "353130"},
	}
	g := New()
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			step, ok := g.Validate(rfcSecret, tt.code, time.Unix(tt.unix, 0))
			if !ok || step != uint64(tt.unix)/period {
				t.Fatalf("Validate = %d, %v, want step %d", step, ok, tt.unix/period)
			}
		})
	}
}

func TestValidate_Window(t *testing.T) {
	g := New()
	key, _ := secretEncoding.DecodeString(rfcSecret)
	const step = 50_000_000
	code := hotp(key, step)
	tests := []struct {
		name   string
		offset int64
		ok     bool
	}{
		{"two steps early", -2, false},
		{"one step early", -1, true},
		{"same step", 0, true},
		{"one step late", 1, true},
		{"two steps late", 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			at := time.Unix(int64(step+tt.offset)*period+10, 0)
			got, ok := g.Validate(rfcSecret, code, at)
			if ok != tt.ok || (ok && got != step) {
				t.Fatalf("Validate = %d, %v, want %v at step %d", got, ok, tt.ok, step)
			}
		})
	}
}

func TestValidate_Rejects(t *testing.T) {
	g := New()
	at := time.Unix(59, 0)
	tests := []struct {
		name   string
		secret string
		code   string
	}{
		{"wrong code", rfcSecret, "287083"},
		{"short code", rfcSecret, "28708"},
		{"long code", rfcSecret, "2870820"},
		{"not base32", "not-base32!", "287082"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := g.Validate(tt.secret, tt.code, at); ok {
				t.Fatal("Validate accepted the code")
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	setup, err := New().Generate("alice+beacon@example.com")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	key, err := secretEncoding.DecodeString(setup.Secret)
	if err != nil || len(key) != secretBytes {
		t.Fatalf("secret %q decodes to %d bytes (%v), want %d", setup.Secret, len(key), err, secretBytes)
	}

	uri, err := url.Parse(setup.Uri)
	if err != nil {
		t.Fatalf("parsing %q: %v", setup.Uri, err)
	}
	if uri.Scheme != "otpauth" || uri.Host != "totp" || uri.Path != "/Beacon:alice+beacon@example.com" {
		t.Fatalf("uri = %q, want otpauth://totp/Beacon:alice+beacon@example.com", setup.Uri)
	}
	want := map[string]string{"secret": setup.Secret, "issuer": "Beacon", "algorithm": "SHA1", "digits": "6", "period": "30"}
	for key, value := range want {
		if got := uri.Query().Get(key); got != value {
			t.Fatalf("query %s = %q, want %q", key, got, value)
		}
	}

	encoded, ok := strings.CutPrefix(setup.QrCode, "data:image/png;base64,")
	if !ok {
		t.Fatalf("qr code %.40q isn't a PNG data URI", setup.QrCode)
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("decoding qr code: %v", err)
	}
	image, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("qr code isn't a PNG: %v", err)
	}
	if size := image.Bounds().Dx(); size != qrCodeSize {
		t.Fatalf("qr code is %d pixels wide, want %d", size, qrCodeSize)
	}

	other, err := New().Generate("alice+beacon@example.com")
	if err != nil || other.Secret == setup.Secret {
		t.Fatalf("second Generate = %q, %v, want a new secret", other.Secret, err)
	}
}
