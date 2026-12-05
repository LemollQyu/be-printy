package routes

import (
	"github.com/LemollQyu/be-printy/app/handler"
	"github.com/LemollQyu/be-printy/middleware"
	models "github.com/LemollQyu/be-printy/models/authentikasi"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, printyHandler handler.PrintyHandler) {
	router.Use(middleware.RequestLogger())

	linkGroup := router.Group("/i")
	linkGroup.GET("/verify-email", printyHandler.VerifyAccountToken)

	groupV1 := router.Group("/api/v1")

	// ---------- publik ----------
	groupV1.GET("/test", printyHandler.Test)
	groupV1.POST("/register", printyHandler.Register)
	groupV1.POST("/resend-verification", printyHandler.SendTokenVerifyAccount)
	groupV1.POST("/login", printyHandler.Login) // satu login untuk customer & admin

	// reset password (publik)
	groupV1.POST("/forgot-password", printyHandler.ForgotPassword)
	groupV1.POST("/resend-otp", printyHandler.ResendOTP)
	groupV1.POST("/check-otp", printyHandler.CheckOTP)
	groupV1.POST("/reset-password", printyHandler.ResetPassword)

	auth := middleware.AuthMiddleware(printyHandler.PrintyUsecase.ValidateSession)

	// ---------- semua user yang login (customer & admin) ----------
	protected := groupV1.Group("")
	protected.Use(auth)
	{
		protected.GET("/me", printyHandler.Me)
	}

	// ---------- khusus customer ----------
	customer := groupV1.Group("/customer")
	customer.Use(auth, middleware.RequireRole(models.RoleCustomer))
	{
		customer.GET("/me", printyHandler.Me)
		// customer.POST("/orders", printyHandler.CreateOrder)
	}

	// ---------- khusus admin ----------
	admin := groupV1.Group("/admin")
	admin.Use(auth, middleware.RequireRole(models.RoleAdmin))
	{
		admin.GET("/me", printyHandler.Me)
		// admin.GET("/orders", printyHandler.ListAllOrders)
		// admin.GET("/users", printyHandler.ListUsers)
	}
}
