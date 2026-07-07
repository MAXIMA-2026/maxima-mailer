package routes

import (
	"mailer-api/internal/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/api/v1/health", handlers.HealthCheck)

	v1 := r.Group("/api-mail/v1")
	{
		v1.POST("/welcome", handlers.SendWelcomeEmail)
		// v1.POST("/verification", handlers.SendVerificationEmail)
	}
}