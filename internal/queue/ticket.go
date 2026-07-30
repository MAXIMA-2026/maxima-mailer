package queue

import (
	"encoding/json"
	"log"

	"mailer-api/internal/dto/request"
	"mailer-api/internal/services"
)

func internalTicketHandler(raw json.RawMessage) error {
	var payload request.InternalTicketPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	if err := services.SendInternalTicket(payload); err != nil {
		return err
	}
	log.Println("Ticket email sent successfully for ticket", payload.TicketID)
	return nil
}

func externalTicketManualPaymentHandler(raw json.RawMessage) error {
	var payload request.ExternalTicketManualPaymentPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	if err := services.SendExternalTicketManualPayment(payload); err != nil {
		return err
	}
	log.Println("Ticket email sent successfully for ticket", payload.TicketID)
	return nil
}

func externalTicketOrderPaidHandler(raw json.RawMessage) error {
	var payload request.ExternalTicketOrderPaidPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	if err := services.SendExternalTicketOrderPaid(payload); err != nil {
		return err
	}
	log.Println("Ticket emails sent successfully for order", payload.OrderID)
	return nil
}

func init() {
	register(InternalTicket, internalTicketHandler)
	register(ExternalTicketManualPayment, externalTicketManualPaymentHandler)
	register(ExternalTicketOrderPaid, externalTicketOrderPaidHandler)
}
