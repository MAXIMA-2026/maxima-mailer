package request

type UserType string

const (
	Panitia     UserType = "panitia"
	Organisator UserType = "organisator"
	Internal    UserType = "internal"
	External    UserType = "external"
)
