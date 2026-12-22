package routes

import (
	"net/http"

	"eventease/controllers"
	"eventease/middleware"
	"eventease/models"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// SetupRouter initializes Gin with middleware, Swagger UI, health, and event routes.
func SetupRouter(db *gorm.DB) *gin.Engine {
	router := gin.New()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.JSONRecovery())

	eventController := controllers.NewEventController(db)

	// Root welcome route with quick links.
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "Welcome to EventEase API",
			Data: gin.H{
				"health":  "/health",
				"events":  "/api/events",
				"swagger": "/swagger/index.html",
			},
		})
	})

	// Health check endpoint.
	router.GET("/health", eventController.HealthCheck)

	// Swagger UI endpoint.
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Event CRUD endpoints.
	eventsGroup := router.Group("/api/events")
	{
		eventsGroup.POST("", eventController.CreateEvent)
		eventsGroup.GET("", eventController.GetAllEvents)
		eventsGroup.GET("/:id", eventController.GetEventByID)
		eventsGroup.PUT("/:id", eventController.UpdateEvent)
		eventsGroup.DELETE("/:id", eventController.DeleteEvent)
	}

	// Consistent 404 response for unknown routes.
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Success: false,
			Message: "Route not found",
		})
	})

	return router
}

