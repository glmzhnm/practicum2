package handlers

import (
	"awesomeProject2/models"
	"encoding/json"
	"net/http"
)

var authors = []models.Author{}
var nextAuthorID = 1

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(authors)
}

func CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var newAuthor models.Author
	if err := json.NewDecoder(r.Body).Decode(&newAuthor); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if newAuthor.Name == "" {
		http.Error(w, "Author name is required", http.StatusBadRequest)
		return
	}

	newAuthor.ID = nextAuthorID
	nextAuthorID++
	authors = append(authors, newAuthor)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newAuthor)
}
