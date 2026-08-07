package qr

import (
	"fmt"

	"mailer-api/internal/models"
)

// ResolveInternalTicketQrPayload fetches the encrypted token row for an
// internal ticket, decrypts it in-memory, and rebuilds the scanner URL.
// The raw token never touches any table or queue — it lives only here,
// for the duration of building one email.
func ResolveInternalTicketQrPayload(ticketID string) (string, error) {
	token, err := models.GetActiveQrTokenByInternalTicketID(ticketID)
	if err != nil {
		return "", fmt.Errorf("fetch qr token: %w", err)
	}

	rawToken, err := DecryptQrToken(token.EncryptedToken, token.EncryptionIv, token.EncryptionAuthTag)
	if err != nil {
		return "", fmt.Errorf("decrypt qr token: %w", err)
	}

	return BuildQrPayload(rawToken), nil
}

// ResolveExternalTicketQrPayload does the same for a single external ticket.
// Called once per ticket ID — an order with quantity > 1 means calling
// this in a loop, one QR per ticket (see SendExternalTicketOrderPaid).
func ResolveExternalTicketQrPayload(ticketID string) (string, error) {
	token, err := models.GetActiveQrTokenByExternalTicketID(ticketID)
	if err != nil {
		return "", fmt.Errorf("fetch qr token: %w", err)
	}

	rawToken, err := DecryptQrToken(token.EncryptedToken, token.EncryptionIv, token.EncryptionAuthTag)
	if err != nil {
		return "", fmt.Errorf("decrypt qr token: %w", err)
	}

	return BuildQrPayload(rawToken), nil
}