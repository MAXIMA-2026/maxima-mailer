package handlers

import (
	"mailer-api/internal/dto/request"
	"mailer-api/internal/dto/response"
	"mailer-api/internal/services"

	"github.com/gin-gonic/gin"
)

func SendRegistration(c *gin.Context) {
	var req request.RegistrationPayload

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := services.SendRegistration(req.ID, req.UserType); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, "Registration email sent successfully.", nil)
}
