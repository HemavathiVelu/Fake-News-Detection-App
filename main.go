package main

import (
	"log"
	"net/http"
	"os"

	"fakenews/database"
	"fakenews/handlers"
	"fakenews/middleware"
)

func main() {
	database.ConnectDB()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/analyze", handlers.AnalyzeHandler)
	mux.HandleFunc("/api/feed", handlers.GetFeedHandler)

	handler := middleware.CORS(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Fake News Detection API running on http://0.0.0.0:%s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal("Server failed:", err)
	}
}
