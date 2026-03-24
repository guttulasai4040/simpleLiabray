package handlers

import (
	"encoding/json"
	"net/http"

	"book-library-api/database"
	"book-library-api/models"
	"book-library-api/utils"

	"github.com/go-chi/chi/v5"
)

func AddBook(w http.ResponseWriter, r *http.Request) {

	var book models.Book
	json.NewDecoder(r.Body).Decode(&book)

	err := database.DB.QueryRow(
		"INSERT INTO books(title,author,year,status) VALUES($1,$2,$3,$4) RETURNING id",
		book.Title, book.Author, book.Year, "available",
	).Scan(&book.ID)

	if err != nil {
		utils.ErrorResponse(w, 500, err.Error())
		return
	}

	utils.JSONResponse(w, 201, book)
}

func GetBooks(w http.ResponseWriter, r *http.Request) {

	rows, _ := database.DB.Query("SELECT id,title,author,year,status FROM books")

	var books []models.Book

	for rows.Next() {
		var book models.Book
		rows.Scan(&book.ID, &book.Title, &book.Author, &book.Year, &book.Status)
		books = append(books, book)
	}

	utils.JSONResponse(w, 200, books)
}

func GetBookByID(w http.ResponseWriter, r *http.Request) {

	id := chi.URLParam(r, "id")

	var book models.Book

	err := database.DB.QueryRow(
		"SELECT id,title,author,year,status FROM books WHERE id=$1",
		id,
	).Scan(&book.ID, &book.Title, &book.Author, &book.Year, &book.Status)

	if err != nil {
		utils.ErrorResponse(w, 404, "Book not found")
		return
	}

	utils.JSONResponse(w, 200, book)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {

	id := chi.URLParam(r, "id")

	var book models.Book
	json.NewDecoder(r.Body).Decode(&book)

	_, err := database.DB.Exec(
		"UPDATE books SET title=$1,author=$2,year=$3 WHERE id=$4",
		book.Title, book.Author, book.Year, id,
	)

	if err != nil {
		utils.ErrorResponse(w, 500, err.Error())
		return
	}

	utils.JSONResponse(w, 200, "Book updated")
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {

	id := chi.URLParam(r, "id")

	_, err := database.DB.Exec("DELETE FROM books WHERE id=$1", id)

	if err != nil {
		utils.ErrorResponse(w, 500, err.Error())
		return
	}

	utils.JSONResponse(w, 200, "Book deleted")
}

func GetBookCount(w http.ResponseWriter, r *http.Request) {

	var count int

	database.DB.QueryRow("SELECT COUNT(*) FROM books").Scan(&count)

	utils.JSONResponse(w, 200, map[string]int{
		"total_books": count,
	})
}

func BorrowBook(w http.ResponseWriter, r *http.Request) {

	id := chi.URLParam(r, "id")

	_, err := database.DB.Exec(
		"UPDATE books SET status='borrowed' WHERE id=$1",
		id,
	)

	if err != nil {
		utils.ErrorResponse(w, 500, err.Error())
		return
	}

	utils.JSONResponse(w, 200, "Book borrowed")
}

func ReturnBook(w http.ResponseWriter, r *http.Request) {

	id := chi.URLParam(r, "id")

	_, err := database.DB.Exec(
		"UPDATE books SET status='available' WHERE id=$1",
		id,
	)

	if err != nil {
		utils.ErrorResponse(w, 500, err.Error())
		return
	}

	utils.JSONResponse(w, 200, "Book returned")
}
