package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create category"))
}

func GetCategories(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Get all categories"))
}

func GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	w.Write([]byte("Get category " + id))
}

func UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	w.Write([]byte("Update category " + id))
}

func DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	w.Write([]byte("Delete category " + id))
}
