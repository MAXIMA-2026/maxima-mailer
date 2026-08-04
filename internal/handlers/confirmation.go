package handlers

import (
	"mailer-api/internal/dto/request"
	"mailer-api/internal/dto/response"
	"mailer-api/internal/services"

	"github.com/gin-gonic/gin"
)

func SendReview(c *gin.Context) {
	var req request.ConfirmationPayload

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := services.SendConfirmation(req.UserID, req.UserType, req.Status); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, "Review Email has been sent!", nil)
}
