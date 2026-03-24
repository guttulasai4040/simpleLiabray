package routes

import (
	"net/http"

	"book-library-api/handlers"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes() http.Handler {

	r := chi.NewRouter()

	r.Post("/books", handlers.AddBook)
	r.Get("/books", handlers.GetBooks)
	r.Get("/books/{id}", handlers.GetBookByID)
	r.Put("/books/{id}", handlers.UpdateBook)
	r.Delete("/books/{id}", handlers.DeleteBook)

	r.Get("/books/count", handlers.GetBookCount)
	r.Put("/books/{id}/borrow", handlers.BorrowBook)
	r.Put("/books/{id}/return", handlers.ReturnBook)

	return r
}
