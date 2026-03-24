package handlers

import (
	"net/http"
)

func GetUserFines(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Get user fines"))
}

func PayFine(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Pay fine"))
}
