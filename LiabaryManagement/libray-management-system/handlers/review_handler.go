package handlers

import (
	"encoding/json"
	"net/http"

	"liabray-management-system/models"
	"liabray-management-system/services"
	"liabray-management-system/utils"
)

func CreateReview(w http.ResponseWriter, r *http.Request) {

	var review models.Review

	json.NewDecoder(r.Body).Decode(&review)

	result, err := services.CreateReview(review)

	if err != nil {
		utils.ErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SuccessResponse(w, "review created", result)
}
