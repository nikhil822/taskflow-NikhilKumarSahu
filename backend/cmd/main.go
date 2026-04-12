package main

import (
	"assignment/taskflow/internal/db"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	_ = godotenv.Load("backend/.env")

	database, err := db.Connect()
	if err != nil {
		log.Fatal("Error in connecting to the database", err)
	}
	defer database.Close()

	log.Println("Successfully connected to the database")
	port := os.Getenv("PORT")

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})
	log.Println("Server running on port:", port)
	http.ListenAndServe(":"+port, nil)
}
