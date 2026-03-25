package handlers

import (
	"awesomeProject2/models"
	"encoding/json"
	"net/http"
	"strconv"
)

var books = []models.Book{}
var nextBookID = 1

func GetBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	categoryFilter := r.URL.Query().Get("category_id")
	var filteredBooks []models.Book

	if categoryFilter != "" {
		catID, _ := strconv.Atoi(categoryFilter)
		for _, b := range books {
			if b.CategoryID == catID {
				filteredBooks = append(filteredBooks, b)
			}
		}
	} else {
		filteredBooks = books
	}

	pageStr := r.URL.Query().Get("page")
	page := 1
	pageSize := 2

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	start := (page - 1) * pageSize
	end := start + pageSize

	if start > len(filteredBooks) {
		json.NewEncoder(w).Encode([]models.Book{})
		return
	}
	if end > len(filteredBooks) {
		end = len(filteredBooks)
	}

	paginatedBooks := filteredBooks[start:end]
	json.NewEncoder(w).Encode(paginatedBooks)
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	var newBook models.Book
	if err := json.NewDecoder(r.Body).Decode(&newBook); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if newBook.Title == "" {
		http.Error(w, "Book title is required", http.StatusBadRequest)
		return
	}
	if newBook.Price <= 0 {
		http.Error(w, "Price must be greater than zero", http.StatusBadRequest)
		return
	}

	newBook.ID = nextBookID
	nextBookID++
	books = append(books, newBook)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newBook)
}

func GetBookByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id") // Note: Requires Go 1.22+
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	for _, b := range books {
		if b.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(b)
			return
		}
	}
	http.Error(w, "Book not found", http.StatusNotFound)
}
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	var updatedBook models.Book
	if err := json.NewDecoder(r.Body).Decode(&updatedBook); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	for i, b := range books {
		if b.ID == id {
			// Update fields while retaining the original ID
			updatedBook.ID = b.ID
			books[i] = updatedBook
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updatedBook)
			return
		}
	}
	http.Error(w, "Book not found", http.StatusNotFound)
}
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	for i, b := range books {
		if b.ID == id {
			// Remove the book from the slice
			books = append(books[:i], books[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Book not found", http.StatusNotFound)
}
