package qr

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"strings"
)

// getEncryptionKey mirrors qr.repo.ts:
//   crypto.createHash("sha256").update(QR_ENCRYPTION_KEY).digest()
// Reads QR_ENCRYPTION_KEY directly from env, no param, per instruction.
func getEncryptionKey() []byte {
	secret := os.Getenv("QR_ENCRYPTION_KEY")
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

// DecryptQrToken mirrors decryptQrToken() in qr.repo.ts exactly.
func DecryptQrToken(encryptedToken, ivB64, authTagB64 string) (string, error) {
	key := getEncryptionKey()

	ciphertext, err := base64.RawURLEncoding.DecodeString(encryptedToken)
	if err != nil {
		return "", fmt.Errorf("decode encryptedToken: %w", err)
	}
	iv, err := base64.RawURLEncoding.DecodeString(ivB64)
	if err != nil {
		return "", fmt.Errorf("decode iv: %w", err)
	}
	authTag, err := base64.RawURLEncoding.DecodeString(authTagB64)
	if err != nil {
		return "", fmt.Errorf("decode authTag: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("new cipher: %w", err)
	}

	gcm, err := cipher.NewGCMWithNonceSize(block, len(iv))
	if err != nil {
		return "", fmt.Errorf("new gcm: %w", err)
	}

	// Node stores ciphertext and authTag as two separate columns;
	// Go's GCM.Open wants them concatenated: ciphertext || tag.
	sealed := append(ciphertext, authTag...)

	plaintext, err := gcm.Open(nil, iv, sealed, nil)
	if err != nil {
		return "", fmt.Errorf("gcm open failed: %w", err)
	}

	return string(plaintext), nil
}

// BuildQrPayload mirrors buildQrPayload() in qr.repo.ts — untouched logic,
// just reading ADMIN_FRONTEND_URL from env directly instead of a param.
func BuildQrPayload(rawToken string) string {
	base := strings.TrimRight(os.Getenv("ADMIN_FRONTEND_URL"), "/")
	return fmt.Sprintf("%s/scanner?t=%s", base, url.QueryEscape(rawToken))
}