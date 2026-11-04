package otpgenerator

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"time"

	"github.com/skip2/go-qrcode"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const (
	issuer      = "Beacon"
	digits      = 6
	period      = 30
	skew        = 1
	secretBytes = 20
	qrCodeSize  = 256
)

var (
	secretEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)
	modulus        = uint32(math.Pow10(digits))
)

type Generator struct{}

func New() *Generator {
	return &Generator{}
}

func (g *Generator) Generate(accountName string) (domain.TotpSetup, error) {
	key := make([]byte, secretBytes)
	rand.Read(key)
	secret := secretEncoding.EncodeToString(key)
	uri := keyUri(accountName, secret)
	png, err := qrcode.Encode(uri, qrcode.Medium, qrCodeSize)
	if err != nil {
		return domain.TotpSetup{}, err
	}
	return domain.TotpSetup{
		Secret: secret,
		Uri:    uri,
		QrCode: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
	}, nil
}

func (g *Generator) Validate(secret string, code string, at time.Time) (uint64, bool) {
	key, err := secretEncoding.DecodeString(secret)
	if err != nil || len(code) != digits {
		return 0, false
	}
	current := uint64(at.Unix()) / period
	for step := current - skew; step <= current+skew; step++ {
		if subtle.ConstantTimeCompare([]byte(hotp(key, step)), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

func keyUri(accountName string, secret string) string {
	query := url.Values{}
	query.Set("secret", secret)
	query.Set("issuer", issuer)
	query.Set("algorithm", "SHA1")
	query.Set("digits", strconv.Itoa(digits))
	query.Set("period", strconv.Itoa(period))
	label := url.PathEscape(issuer + ":" + accountName)
	return "otpauth://totp/" + label + "?" + query.Encode()
}

func hotp(key []byte, counter uint64) string {
	mac := hmac.New(sha1.New, key)
	mac.Write(binary.BigEndian.AppendUint64(nil, counter))
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%0*d", digits, value%modulus)
}
