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
	ExternalTicketManualPayment MailType = "EXTERNAL_TICKET_MANUAL_PAYMENT"
	ExternalTicketOrderPaid     MailType = "EXTERNAL_TICKET_ORDER_PAID"

	StateRegistration MailType = "STATE_REGISTRATION"

	ForgotPassword     MailType = "FORGOT_PASSWORD"
	Announcement       MailType = "ANNOUNCEMENT"        // ← already existed — this is the per-user send
	AnnouncementProcess MailType = "ANNOUNCEMENT_PROCESS" // ← NEW — the fan-out trigger
	Reminder           MailType = "REMINDER"
)
