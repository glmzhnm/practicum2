package handlers

import (
	"awesomeProject2/models"
	"encoding/json"
	"net/http"
)

var categories = []models.Category{}
var nextCategoryID = 1

func GetCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var newCategory models.Category
	if err := json.NewDecoder(r.Body).Decode(&newCategory); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if newCategory.Name == "" {
		http.Error(w, "Category name is required", http.StatusBadRequest)
		return
	}

	newCategory.ID = nextCategoryID
	nextCategoryID++
	categories = append(categories, newCategory)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newCategory)
}
