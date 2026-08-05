package request

type InternalTicketPayload struct {
	TicketID string `json:"ticketId"`
}

type ExternalTicketManualPaymentPayload struct {
	TicketID string `json:"ticketId"`
}

type ExternalTicketOrderPaidTicket struct {
	TicketID string `json:"ticketId"`
}

type ExternalTicketOrderPaidPayload struct {
	OrderID        string                          `json:"orderId"`
	ExternalUserID string                          `json:"externalUserId"`
	GrossAmountIdr int64                            `json:"grossAmountIdr"`
	Quantity       int                              `json:"quantity"`
	PaidAt         string                           `json:"paidAt"`
	Tickets        []ExternalTicketOrderPaidTicket `json:"tickets"`
}