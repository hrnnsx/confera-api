package server

import (
	"confera/internal/middleware"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.GET("/", s.HelloWorldHandler)
	r.GET("/health", s.healthHandler)

	// public
	r.GET(
		"/api/certificates/verify/:code",
		s.certificateHandler.Verify,
	)

	// authentication
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", s.authHandler.Register)
		auth.POST("/login", s.authHandler.Login)
	}

	// all authenticated users
	user := r.Group("/api/user")
	user.Use(middleware.Auth(s.jwks, s.issuer))
	{
		user.GET("/me", s.userHandler.GetProfile)
		user.PATCH("/update", s.userHandler.UpdateProfile)
	}

	// admin only
	admin := r.Group("/api/admin")
	admin.Use(middleware.Auth(s.jwks, s.issuer), middleware.RequireRole("admin"))
	{
		admin.GET("/users", s.adminHandler.GetUsers)
		admin.PATCH("/users/role", s.adminHandler.UpdateUserRole)
	}

	// authenticated event browsing
	events := r.Group("/api/events")
	events.Use(middleware.Auth(s.jwks, s.issuer))
	{
		events.GET("", s.eventHandler.GetAllEvents)
		events.GET("/:id", s.eventHandler.GetEventByID)
		events.GET("/:id/documents", s.eventDocumentHandler.GetByEventID)
	}

	// participant registration and ticket access
	participantRegistrations := r.Group("/api")
	participantRegistrations.Use(middleware.Auth(s.jwks, s.issuer), middleware.RequireRole("participant"))
	{
		participantRegistrations.POST("/events/:id/register", s.registrationHandler.CreateRegistration)
		participantRegistrations.GET("/registrations/me", s.registrationHandler.GetMyRegistrations)
		participantRegistrations.GET("/registrations/:id", s.registrationHandler.GetRegistrationByID)
		participantRegistrations.GET("/attendance/me", s.attendanceHandler.GetMyAttendance)
		participantRegistrations.GET("/certificates/me", s.certificateHandler.GetMyCertificates)
		participantRegistrations.GET("/certificates/:id/download", s.certificateHandler.GetMyCertificateDownloadURL)
	}

	// participant reviews
	participantReviews := r.Group("/api/reviews")
	participantReviews.Use(middleware.Auth(s.jwks, s.issuer), middleware.RequireRole("participant"))
	{
		participantReviews.POST("", s.reviewHandler.CreateReview)
		participantReviews.GET("/me", s.reviewHandler.GetMyReviews)
		participantReviews.PATCH("/:id", s.reviewHandler.UpdateReview)
		participantReviews.DELETE("/:id", s.reviewHandler.DeleteReview)
	}

	// committee registration management and check-in
	committeeRegistrations := r.Group("/api")
	committeeRegistrations.Use(middleware.Auth(s.jwks, s.issuer), middleware.RequireRole("committee"))
	{
		committeeRegistrations.GET("/events/:id/registrations", s.registrationHandler.GetEventRegistrations)
		committeeRegistrations.POST("/tickets/check-in", s.registrationHandler.CheckIn)
		committeeRegistrations.GET("/events/:id/attendance", s.attendanceHandler.GetEventAttendance)
		committeeRegistrations.PATCH("/registrations/:id/attendance", s.attendanceHandler.UpdateAttendance)
		committeeRegistrations.POST("/certificates", s.certificateHandler.Issue)
	}

	// committee event management
	committeeEvents := r.Group("/api/events")
	committeeEvents.Use(middleware.Auth(s.jwks, s.issuer), middleware.RequireRole("committee"))
	{
		committeeEvents.POST("", s.eventHandler.CreateEvent)
		committeeEvents.PATCH("/:id", s.eventHandler.UpdateEvent)
		committeeEvents.DELETE("/:id", s.eventHandler.DeleteEvent)

		committeeEvents.PATCH("/:id/status", s.eventHandler.UpdateEventStatus)
		committeeEvents.PATCH("/:id/complete", s.eventHandler.CompleteEvent)

		committeeEvents.POST("/:id/documents", s.eventDocumentHandler.Upload)
		committeeEvents.DELETE("/documents/:id", s.eventDocumentHandler.Delete)

		committeeRegistrations.GET("/events/:id/reviews", s.reviewHandler.GetEventReviews)
	}

	documents := r.Group("/api/documents")
	documents.Use(middleware.Auth(s.jwks, s.issuer))
	{
		documents.GET("/:id/download", s.eventDocumentHandler.Download)
	}

	return r
}

func (s *Server) HelloWorldHandler(c *gin.Context) {
	resp := make(map[string]string)
	resp["message"] = "Hello World"

	c.JSON(http.StatusOK, resp)
}

func (s *Server) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, s.db.Health())
}
