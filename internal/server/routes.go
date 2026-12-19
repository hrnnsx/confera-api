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
		AllowOrigins:     []string{"http://localhost:5173"}, // Add your frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true, // Enable cookies/auth
	}))

	r.GET("/", s.HelloWorldHandler)
	r.GET("/health", s.healthHandler)

	// authentication
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", s.authHandler.Register)
		auth.POST("/login", s.authHandler.Login)
	}

	// all user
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

	// Public to authenticated users
	events := r.Group("/api/events")
	events.Use(middleware.Auth(s.jwks, s.issuer))
	{
		events.GET("", s.eventHandler.GetAllEvents)
		events.GET("/:id", s.eventHandler.GetEventByID)
	}

	// Committee only
	committeeEvents := r.Group("/api/events")
	committeeEvents.Use(middleware.Auth(s.jwks, s.issuer), middleware.RequireRole("committee"))
	{
		committeeEvents.POST("", s.eventHandler.CreateEvent)
		committeeEvents.PATCH("/:id", s.eventHandler.UpdateEvent)
		committeeEvents.DELETE("/:id", s.eventHandler.DeleteEvent)
		committeeEvents.PATCH("/:id/complete", s.eventHandler.CompleteEvent)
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
