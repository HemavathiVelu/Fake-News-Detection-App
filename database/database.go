package database

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var Client *firestore.Client
var Ctx context.Context

func ConnectDB() {
	Ctx = context.Background()

	var app *firebase.App
	var err error

	// Try to find the local service account file first
	serviceAccountFile := "fake-news-a72c3-firebase-adminsdk-fbsvc-8f3e6193b1.json"
	firebaseCreds := os.Getenv("FIREBASE_CREDENTIALS_JSON")
	
	if _, err := os.Stat(serviceAccountFile); err == nil {
		// File exists, use it
		opt := option.WithCredentialsFile(serviceAccountFile)
		app, err = firebase.NewApp(Ctx, nil, opt)
	} else if firebaseCreds != "" {
		// Use environment variable if file is missing (e.g. on Render)
		opt := option.WithCredentialsJSON([]byte(firebaseCreds))
		app, err = firebase.NewApp(Ctx, nil, opt)
	} else {
		// Fallback to default credentials
		app, err = firebase.NewApp(Ctx, nil)
	}
	
	if err != nil {
		log.Fatalf("Error initializing Firebase App: %v\n", err)
	}

	Client, err = app.Firestore(Ctx)
	if err != nil {
		log.Fatalf("Error initializing Firestore client: %v\n", err)
	}

	log.Println("Firestore connected successfully.")
}
