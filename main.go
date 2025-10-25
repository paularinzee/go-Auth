package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/paularinzee/go-authentication/config"
	"github.com/paularinzee/go-authentication/helpers"
	"github.com/paularinzee/go-authentication/routes"
)

func main() {
	log.Println("🚀 Starting authentication service...")

	// 1️⃣ Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ No .env file found. Using system environment variables...")
	}

	// 2️⃣ Connect to MongoDB
	client := config.ConnectDB()
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("⚠️ Error disconnecting MongoDB: %v\n", err)
		}
	}()
	log.Println("✅ MongoDB connection established")

	// 3️⃣ Load or generate JWT secret
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Println("⚠️ JWT_SECRET not set. Generating a temporary secret key...")
		jwtSecret = config.GenerateRandomKey()
	}
	helpers.SetJWTKey(jwtSecret)
	fmt.Printf("🔑 JWT Secret Key: %s\n", jwtSecret)

	// 4️⃣ Initialize Gin router
	r := gin.Default()

	// 5️⃣ Setup routes
	routes.SetupRoutes(r)

	// 6️⃣ Start the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // default port
	}
	addr := fmt.Sprintf(":%s", port)

	log.Printf("🌍 Server running on http://localhost%s\n", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
