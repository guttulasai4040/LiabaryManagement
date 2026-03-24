package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"liabray-management-system/models"
	"liabray-management-system/services"
	"liabray-management-system/utils"

	"github.com/go-chi/chi/v5"
)

func CreateBook(w http.ResponseWriter, r *http.Request) {

	var book models.Book

	json.NewDecoder(r.Body).Decode(&book)

	result, err := services.CreateBook(book)

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "book created", result)
}

func GetBooks(w http.ResponseWriter, r *http.Request) {

	books, err := services.GetBooks()

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "books fetched", books)
}

func GetBook(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	book, err := services.GetBookByID(id)

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusNotFound)
		return
	}

	utils.SuccessResponse(w, "book fetched", book)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	err := services.DeleteBook(id)

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "book deleted", nil)
}
