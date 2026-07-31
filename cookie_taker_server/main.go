package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	collection *mongo.Collection
	consoleLogger = log.New(os.Stdout, "[SERVER] ", log.LstdFlags)
)

func init() {
	// 1. Get Connection String from Environment Variable
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		log.Fatal("You must set the MONGODB_URI environment variable")
	}

	// 2. Connect to MongoDB Atlas
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(clientOptions)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB: ", err)
	}

	// 3. Verify Connection
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("Failed to ping MongoDB: ", err)
	}

	consoleLogger.Println("Connected to MongoDB Atlas!")

	// 4. Select Database and Collection
	collection = client.Database("my_app_db").Collection("fetch_points")
}

func main() {
	http.HandleFunc("/fetch", handleFetch)

	serverAddr := ":8080"
	consoleLogger.Printf("Starting server on %s", serverAddr)

	if err := http.ListenAndServe(serverAddr, nil); err != nil {
		log.Fatal("Server failed: ", err)
	}
}

func handleFetch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Read Body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// 2. Prepare Document for MongoDB
	// We store the raw body as a string field named "data"
	// and add a server-side timestamp.
	doc := bson.D{
		{Key: "data", Value: string(body)},
		{Key: "timestamp", Value: time.Now()},
		{Key: "ip", Value: r.RemoteAddr},
	}

	// 3. Insert into Database
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := collection.InsertOne(ctx, doc)
	if err != nil {
		consoleLogger.Printf("DB Insert Error: %v", err)
		http.Error(w, "Failed to save data", http.StatusInternalServerError)
		return
	}

	// 4. Log and Respond
	consoleLogger.Printf("Saved to DB with ID: %v", result.InsertedID)
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status": "success", "id": "%s"}`, result.InsertedID)
}   