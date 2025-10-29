package handlers

import (
	"encoding/json"
	"golang-user-crud/internal/domain/usecases"
	"net/http"
)

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req usecases.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, Response{
			Error: "Invalid request body: " + err.Error(),
		})
		return
	}

	// Basic validation
	if req.Name == "" || req.Email == "" || req.PhoneNumber == "" {
		writeJSONResponse(w, http.StatusBadRequest, Response{
			Error: "Name, email, and phone number are required",
		})
		return
	}

	user, err := h.userUsecase.CreateUser(r.Context(), &req)
	if err != nil {
		switch err {
		case usecases.ErrNationalityNotFound:
			writeJSONResponse(w, http.StatusBadRequest, Response{
				Error: "Nationality not found",
			})
		case usecases.ErrInvalidDate:
			writeJSONResponse(w, http.StatusBadRequest, Response{
				Error: "Invalid date format. Use YYYY-MM-DD",
			})
		default:
			writeJSONResponse(w, http.StatusInternalServerError, Response{
				Error: "Failed to create user: " + err.Error(),
			})
		}
		return
	}

	writeJSONResponse(w, http.StatusCreated, Response{
		Message: "User created successfully",
		Data:    user,
	})
}
