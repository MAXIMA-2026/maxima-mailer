package request

type ConfirmationStatus string 

const (
	Accepted ConfirmationStatus = "accepted"
	Rejected ConfirmationStatus = "rejected"
)

type ConfirmationRequest struct {
    ID       string             `json:"id" binding:"required"`
    UserType UserType           `json:"userType" binding:"required"`
    Status   ConfirmationStatus `json:"status" binding:"required"`
}