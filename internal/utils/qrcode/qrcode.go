package qrcode

import (
	"encoding/base64"

	goqrcode "github.com/skip2/go-qrcode"
)

const (
	DefaultSize  = 256
	DefaultLevel = goqrcode.Medium
)

// GeneratePNG returns the QR code as PNG bytes.
func GeneratePNG(content string) ([]byte, error) {
	return goqrcode.Encode(content, DefaultLevel, DefaultSize)
}

// GeneratePNGWithOptions allows customizing the error correction level and size.
func GeneratePNGWithOptions(
	content string,
	level goqrcode.RecoveryLevel,
	size int,
) ([]byte, error) {
	return goqrcode.Encode(content, level, size)
}

// GenerateBase64 returns a data URI suitable for HTML <img src="">.
func GenerateBase64(content string) (string, error) {
	png, err := GeneratePNG(content)
	if err != nil {
		return "", err
	}

	return "data:image/png;base64," +
		base64.StdEncoding.EncodeToString(png), nil
}
