package handlers

import (
	"net/http"

	"liabray-management-system/models"
	"liabray-management-system/services"
	"liabray-management-system/utils"
)

func Register(w http.ResponseWriter, r *http.Request) {

	if err := r.ParseForm(); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid form data")
		return
	}

	user := models.User{
		Name:     r.FormValue("name"),
		Email:    r.FormValue("email"),
		Password: r.FormValue("password"),
	}

	result, err := services.RegisterUser(user)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(w, http.StatusCreated, result)
}

func Login(w http.ResponseWriter, r *http.Request) {

	if err := r.ParseForm(); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid form data")
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	token, err := services.LoginUser(email, password)
	if err != nil {
		utils.ErrorResponse(w, http.StatusUnauthorized, err.Error())
		return
	}

	utils.SuccessResponse(w, http.StatusOK, map[string]string{
		"token": token,
	})
}
