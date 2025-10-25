package config

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client
var dbName string

// ConnectDB initializes and returns a MongoDB client connection
func ConnectDB() *mongo.Client {
	// Load environment variables from .env file (if present)
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ No .env file found, using system environment variables")
	}

	mongoURI := os.Getenv("MONGODB_URI")
	dbName = os.Getenv("MONGODB_DATABASE")

	if mongoURI == "" || dbName == "" {
		log.Fatal("❌ Missing MONGODB_URI or MONGODB_DATABASE in environment")
	}

	log.Printf("Connecting to MongoDB at %s...\n", mongoURI)

	clientOptions := options.Client().ApplyURI(mongoURI)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatalf("❌ Failed to connect to MongoDB: %v", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("❌ MongoDB not reachable: %v", err)
	}

	log.Println("✅ Successfully connected to MongoDB!")
	Client = client
	return client
}

// OpenCollection returns a collection reference from the configured database
func OpenCollection(collectionName string) *mongo.Collection {
	if Client == nil {
		log.Fatal("MongoDB client is not initialized. Please call ConnectDB first.")
	}
	return Client.Database(dbName).Collection(collectionName)
}
