package handlers

import (
	"mailer-api/internal/dto/request"
	"mailer-api/internal/dto/response"
	"mailer-api/internal/services"

	"github.com/gin-gonic/gin"
)

func sendAnnouncement(c *gin.Context) {
	var req request.AnnouncementPayload

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := services.

}