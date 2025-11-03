package main

import (
	"log"
	"os"

	"trapp1stein/internal/db"
	"trapp1stein/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// DB connect
	dsn := "host=db user=postgres password=postgres dbname=go_user_api port=5432 sslmode=disable"
	if err := db.Connect(dsn); err != nil {
		log.Fatalf("DB connect error: %v", err)
	}

	r := gin.Default()
	api := r.Group("/api")
	{
		api.GET("/users", handlers.GetUsers)
		api.POST("/users", handlers.CreateUser)
		api.GET("/users/:id", handlers.GetUser)
		api.PUT("/users/:id", handlers.UpdateUser)
		api.DELETE("/users/:id", handlers.DeleteUser)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}
