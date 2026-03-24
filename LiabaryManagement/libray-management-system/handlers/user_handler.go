package handlers

import (
	"net/http"
	"strconv"

	"liabray-management-system/services"
	"liabray-management-system/utils"

	"github.com/go-chi/chi/v5"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {

	users, err := services.GetAllUsers()

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "users fetched", users)
}

func GetUser(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	user, err := services.GetUserByID(id)

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusNotFound)
		return
	}

	utils.SuccessResponse(w, "user fetched", user)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {

	idParam := chi.URLParam(r, "id")

	id, _ := strconv.Atoi(idParam)

	err := services.DeleteUser(id)

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "user deleted", nil)
}
