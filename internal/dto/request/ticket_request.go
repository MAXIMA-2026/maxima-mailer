package request

type TicketRequest struct {
	ID       string   `json:"id" binding:"required"`
	UserType UserType `json:"userType" binding:"required"`
}