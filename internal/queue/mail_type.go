package queue

type MailType string

const (
	InternalRegistration    MailType = "INTERNAL_REGISTRATION"
	ExternalRegistration    MailType = "EXTERNAL_REGISTRATION"
	PanitiaRegistration     MailType = "PANITIA_REGISTRATION"
	OrganisatorRegistration MailType = "ORGANISATOR_REGISTRATION"
	PanitiaAcceptance       MailType = "PANITIA_ACCEPTANCE"
	OrganisatorAcceptance   MailType = "ORGANISATOR_ACCEPTANCE"

	InternalTicket              MailType = "INTERNAL_TICKET"
	ExternalTicketManualPayment MailType = "EXTERNAL_TICKET_MANUAL_PAYMENT" // was ExternalTicket
	ExternalTicketOrderPaid     MailType = "EXTERNAL_TICKET_ORDER_PAID"     // new: Midtrans success path

	StateRegistration			MailType = "STATE_REGISTRATION"

	ForgotPassword MailType = "FORGOT_PASSWORD"
	Announcement   MailType = "ANNOUNCEMENT"
	Reminder       MailType = "REMINDER"
)
