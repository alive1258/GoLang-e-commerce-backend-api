package main

import (
	"log"

	"github.com/alive1258/commercecore/internal/app"
)

// @title CommerceCore API
// @version 1.0
// @description Production-oriented E-Commerce Backend API.
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	if err := app.Run(); err != nil {
		log.Fatalf("application failed: %v", err)
	}
}