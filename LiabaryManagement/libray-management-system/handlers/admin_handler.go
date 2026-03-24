package handlers

import "net/http"

func GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Admin dashboard stats"))
}

func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Admin get all users"))
}

func BlockUser(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Admin block user"))
}
