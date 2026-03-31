package main

import (
	"github.com/alfarizi/feature-flag/database"
	"github.com/alfarizi/feature-flag/handlers"
	"github.com/alfarizi/feature-flag/logger"
	"github.com/alfarizi/feature-flag/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	logger.InitLogger()
	defer logger.Sync()

	database.InitDB()
	database.InitRedis()

	r := gin.Default()

	// Flags Management (Requires Auth)
	flagRoutes := r.Group("/flags")
	flagRoutes.Use(middleware.AuthMiddleware())
	{
		flagRoutes.POST("", handlers.CreateFlag)
		flagRoutes.GET("", handlers.GetFlags)
		flagRoutes.GET("/:id", handlers.GetFlag)
		flagRoutes.PUT("/:id", handlers.UpdateFlag)
		flagRoutes.DELETE("/:id", handlers.DeleteFlag)
	}

	// Evaluation Route (Public or separate key in real life, but for now let's keep it public for SDK)
	r.POST("/evaluate/:key", handlers.EvaluateFlag)

	r.Run(":8085")
}
