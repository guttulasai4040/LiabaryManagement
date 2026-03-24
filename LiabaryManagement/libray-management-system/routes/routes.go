package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"liabray-management-system/handlers"
	"liabray-management-system/middleware"
)

func RegisterRoutes() *chi.Mux {

	r := chi.NewRouter()

	// Global Middlewares
	r.Use(middleware.Logger)

	// Health Check
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Library Management System API Running"))
	})

	// ---------------- AUTH ROUTES ----------------
	r.Route("/auth", func(r chi.Router) {

		r.Post("/register", handlers.Register)
		r.Post("/login", handlers.Login)

	})

	// ---------------- USER ROUTES ----------------
	r.Route("/users", func(r chi.Router) {

		r.Use(middleware.AuthMiddleware)

		r.Get("/", handlers.GetUsers)
		r.Get("/{id}", handlers.GetUser)
		r.Delete("/{id}", handlers.DeleteUser)

	})

	// ---------------- BOOK ROUTES ----------------
	r.Route("/books", func(r chi.Router) {

		r.Get("/", handlers.GetBooks)
		r.Get("/{id}", handlers.GetBook)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware)

			r.Post("/", handlers.CreateBook)
			// r.Put("/{id}", handlers.UpdateBook)
			r.Delete("/{id}", handlers.DeleteBook)
		})

	})

	// ---------------- AUTHOR ROUTES ----------------
	r.Route("/authors", func(r chi.Router) {

		r.Get("/", handlers.GetAuthors)
		r.Post("/", handlers.CreateAuthor)

	})

	// ---------------- CATEGORY ROUTES ----------------
	r.Route("/categories", func(r chi.Router) {

		r.Get("/", handlers.GetCategories)
		r.Post("/", handlers.CreateCategory)

	})

	// ---------------- BORROW ROUTES ----------------
	r.Route("/borrow", func(r chi.Router) {

		r.Use(middleware.AuthMiddleware)

		r.Post("/", handlers.BorrowBook)
		r.Post("/return", handlers.ReturnBook)

	})

	// ---------------- RESERVATION ROUTES ----------------
	r.Route("/reservations", func(r chi.Router) {

		r.Use(middleware.AuthMiddleware)

		r.Post("/", handlers.CreateReservation)
		// r.Get("/", handlers.GetReservations)

	})

	// ---------------- REVIEW ROUTES ----------------
	r.Route("/reviews", func(r chi.Router) {

		// r.Get("/", handlers.GetReviews)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware)

			r.Post("/", handlers.CreateReview)
		})

	})

	// ---------------- FINE ROUTES ----------------
	r.Route("/fines", func(r chi.Router) {

		r.Use(middleware.AuthMiddleware)

		// r.Get("/", handlers.GetFines)
		// r.Post("/pay", handlers.PayFine)

	})

	return r
}