package main

import (
	"log"

	"github.com/Mohand-Hatem/task-management/internal/config"
	"github.com/Mohand-Hatem/task-management/internal/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	log.Println("Database connected")

	router := gin.Default()

	routes.SetupRoutes(router, db)

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
