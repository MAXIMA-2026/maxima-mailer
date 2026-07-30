// dto/ticket.go
package request

// InternalTicketPayload — postInternalTicket
type InternalTicketPayload struct {
	TicketID  string `json:"ticketId"`
	QrPayload string `json:"qrPayload"`
}

// ExternalTicketManualPaymentPayload — manualPaymentExternalTicket
type ExternalTicketManualPaymentPayload struct {
	TicketID  string `json:"ticketId"`
	QrPayload string `json:"qrPayload"`
}

// ExternalTicketOrderPaidTicket is one ticket within a paid order.
// An order can produce multiple tickets (order.quantity > 1),
// each with its own QR.
type ExternalTicketOrderPaidTicket struct {
	TicketID  string `json:"ticketId"`
	QrPayload string `json:"qrPayload"`
}

// ExternalTicketOrderPaidPayload — materializePaidTickets (Midtrans success path)
type ExternalTicketOrderPaidPayload struct {
	OrderID        string                          `json:"orderId"`
	ExternalUserID string                          `json:"externalUserId"`
	GrossAmountIdr int64                           `json:"grossAmountIdr"`
	Quantity       int                             `json:"quantity"`
	PaidAt         string                          `json:"paidAt"` // ISO 8601 string
	Tickets        []ExternalTicketOrderPaidTicket `json:"tickets"`
}
