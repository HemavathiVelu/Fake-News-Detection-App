package handlers

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"

	"cloud.google.com/go/firestore"
	"fakenews/database"
	"google.golang.org/api/iterator"
)

type ArticleRequest struct {
	Content string `json:"content"`
}

type ArticleResponse struct {
	ID        string `json:"id" firestore:"-"` // Firestore Document ID
	Content   string `json:"content" firestore:"content"`
	Score     int    `json:"score" firestore:"score"`
	IsFake    bool   `json:"is_fake" firestore:"is_fake"`
	CreatedAt string `json:"created_at" firestore:"-"`       // Formatted as string for JSON
	CreatedAtFS time.Time `json:"-" firestore:"created_at"` // Real timestamp for Firestore
}

func AnalyzeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// Pseudo-analysis (Random score for demonstration)
	score := rand.Intn(100)
	isFake := score > 50
	now := time.Now()

	newArticle := ArticleResponse{
		Content:   req.Content,
		Score:     score,
		IsFake:    isFake,
		CreatedAtFS: now,
	}

	docRef, _, err := database.Client.Collection("articles").Add(database.Ctx, newArticle)
	if err != nil {
		log.Println("Failed to add article to Firestore:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Fill in response properties that are derived/formatted
	newArticle.ID = docRef.ID
	newArticle.CreatedAt = now.Format(time.RFC3339)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newArticle)
}

func GetFeedHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	iter := database.Client.Collection("articles").
		OrderBy("created_at", firestore.Desc).
		Limit(20).
		Documents(database.Ctx)

	var articles []ArticleResponse
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Println("Failed to iterate through documents:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		var a ArticleResponse
		if err := doc.DataTo(&a); err != nil {
			log.Println("Failed to parse document data:", err)
			continue
		}
		
		a.ID = doc.Ref.ID
		a.CreatedAt = a.CreatedAtFS.Format(time.RFC3339)
		articles = append(articles, a)
	}

	if articles == nil {
		articles = []ArticleResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(articles)
}
