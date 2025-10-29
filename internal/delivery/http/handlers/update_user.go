package handlers

import (
	"encoding/json"
	"golang-user-crud/internal/domain/usecases"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["id"])
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, Response{
			Error: "Invalid user ID",
		})
		return
	}

	var req usecases.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, Response{
			Error: "Invalid request body: " + err.Error(),
		})
		return
	}

	user, err := h.userUsecase.UpdateUser(r.Context(), userID, &req)
	if err != nil {
		switch err {
		case usecases.ErrUserNotFound:
			writeJSONResponse(w, http.StatusNotFound, Response{
				Error: "User not found",
			})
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
				Error: "Failed to update user: " + err.Error(),
			})
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, Response{
		Message: "User updated successfully",
		Data:    user,
	})
}
