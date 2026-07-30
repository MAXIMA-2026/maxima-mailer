package request

type ConfirmationStatus string

const (
	Accepted ConfirmationStatus = "accepted"
	Rejected ConfirmationStatus = "rejected"
)

type ConfirmationPayload struct {
	UserID   string             `json:"userId" binding:"required"`
	UserType UserType           `json:"userType" binding:"required"`
	Status   ConfirmationStatus `json:"status" binding:"required"`
}
