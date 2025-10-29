package handlers

import (
	"golang-user-crud/internal/domain/usecases"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["id"])
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, Response{
			Error: "Invalid user ID",
		})
		return
	}

	if err := h.userUsecase.DeleteUser(r.Context(), userID); err != nil {
		switch err {
		case usecases.ErrUserNotFound:
			writeJSONResponse(w, http.StatusNotFound, Response{
				Error: "User not found",
			})
		default:
			writeJSONResponse(w, http.StatusInternalServerError, Response{
				Error: "Failed to delete user: " + err.Error(),
			})
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, Response{
		Message: "User deleted successfully",
	})
}
