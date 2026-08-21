package request

type StateRegistrationPayload struct {
	MahasiswaUserID string `json:"mahasiswaUserId"`
	StateID         int    `json:"stateId"`
}