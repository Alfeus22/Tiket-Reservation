package main

import (
	"os"

	"github.com/Alfeus22/Tiket-go/config"
	"github.com/Alfeus22/Tiket-go/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	r := gin.Default()

	routes.SetupRoutes(r)

	// jalankan server http
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}
