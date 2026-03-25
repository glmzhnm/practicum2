package main

import (
	"awesomeProject2/handlers"
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /books", handlers.GetBooks)
	mux.HandleFunc("POST /books", handlers.CreateBook)
	mux.HandleFunc("GET /books/{id}", handlers.GetBookByID)
	mux.HandleFunc("PUT /books/{id}", handlers.UpdateBook)
	mux.HandleFunc("DELETE /books/{id}", handlers.DeleteBook)

	mux.HandleFunc("GET /authors", handlers.GetAuthors)
	mux.HandleFunc("POST /authors", handlers.CreateAuthor)

	mux.HandleFunc("GET /categories", handlers.GetCategories)
	mux.HandleFunc("POST /categories", handlers.CreateCategory)

	port := ":8080"
	fmt.Println("Server is running on http://localhost" + port)

	if err := http.ListenAndServe(port, mux); err != nil {
		fmt.Println("Error starting server:", err)
	}
}
