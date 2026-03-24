package handlers

import (
	"encoding/json"
	"net/http"

	"liabray-management-system/services"
	"liabray-management-system/utils"
)

func BorrowBook(w http.ResponseWriter, r *http.Request) {

	var data map[string]int

	json.NewDecoder(r.Body).Decode(&data)

	borrow, err := services.BorrowBook(
		data["user_id"],
		data["book_id"],
	)

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "book borrowed", borrow)
}

func ReturnBook(w http.ResponseWriter, r *http.Request) {

	var data map[string]int

	json.NewDecoder(r.Body).Decode(&data)

	err := services.ReturnBook(data["borrow_id"])

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "book returned", nil)
}
