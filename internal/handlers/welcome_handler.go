package handlers

import (
	"net/http"

	"mailer-api/internal/dto/request"
	"mailer-api/internal/mailer/services"
	"mailer-api/internal/models"

	"github.com/gin-gonic/gin"
)

func SendWelcomeEmail(c *gin.Context) {
	var req request.WelcomeRequest

	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	user, err := models.GetMahasiswaUserByID(req.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H {
			"message": "Mahasiswa Not Found",
		})
		return
	}

	if err := services.SendWelcomeEmail(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H {
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H {
		"message": "Welcome email sent successfully!",
	})
}