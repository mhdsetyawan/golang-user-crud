package routes

import (
	"encoding/json"
	"golang-user-crud/internal/delivery/http/handlers"
	"golang-user-crud/internal/delivery/http/middleware"
	"net/http"

	"github.com/gorilla/mux"
)

type Router struct {
	userHandler *handlers.UserHandler
}

func NewRouter(userHandler *handlers.UserHandler) *Router {
	return &Router{
		userHandler: userHandler,
	}
}

func (r *Router) SetupRoutes() *mux.Router {
	router := mux.NewRouter().StrictSlash(true)

	// Apply global middleware
	router.Use(middleware.Logger)
	router.Use(middleware.CORS)
	router.Use(middleware.ContentTypeJSON)

	// Health check route
	router.HandleFunc("/health", r.healthCheck).Methods("GET")

	// API routes version 1
	apiV1 := router.PathPrefix("/api/v1").Subrouter()

	// User routes
	userRoutes := apiV1.PathPrefix("/users").Subrouter()
	userRoutes.HandleFunc("", r.userHandler.ListUser).Methods("GET")
	userRoutes.HandleFunc("", r.userHandler.CreateUser).Methods("POST")
	userRoutes.HandleFunc("/{id}", r.userHandler.GetUser).Methods("GET")
	userRoutes.HandleFunc("/{id}", r.userHandler.UpdateUser).Methods("PUT")
	userRoutes.HandleFunc("/{id}", r.userHandler.DeleteUser).Methods("DELETE")

	// Handle 404 - Route Not Found
	router.NotFoundHandler = http.HandlerFunc(r.notFoundHandler)

	// Handle Method Not Allowed
	router.MethodNotAllowedHandler = http.HandlerFunc(r.methodNotAllowedHandler)

	return router
}

func (r *Router) healthCheck(w http.ResponseWriter, req *http.Request) {
	response := map[string]interface{}{
		"status":  "OK",
		"message": "Server is running",
		"version": "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (r *Router) notFoundHandler(w http.ResponseWriter, req *http.Request) {
	response := handlers.Response{
		Error: "Route not found",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(response)
}

func (r *Router) methodNotAllowedHandler(w http.ResponseWriter, req *http.Request) {
	response := handlers.Response{
		Error: "Method not allowed",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusMethodNotAllowed)
	json.NewEncoder(w).Encode(response)
}
