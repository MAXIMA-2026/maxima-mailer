package request

type WelcomeRequest struct {
    ID string `json:"id" validate:"required,uuid"`
}