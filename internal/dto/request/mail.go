package request

type UserType string

const (
	Panitia     UserType = "panitia"
	Organisator UserType = "organisator"
	Internal    UserType = "internal"
	External    UserType = "external"
)

type RegistrationRequest struct {
	ID       string   `json:"id" binding:"required"`
	UserType UserType `json:"userType" binding:"required"`
}