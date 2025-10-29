package handlers

import (
	"golang-user-crud/internal/domain/usecases"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["id"])
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, Response{
			Error: "Invalid user ID",
		})
		return
	}

	user, err := h.userUsecase.GetUserByID(r.Context(), userID)
	if err != nil {
		switch err {
		case usecases.ErrUserNotFound:
			writeJSONResponse(w, http.StatusNotFound, Response{
				Error: "User not found",
			})
		default:
			writeJSONResponse(w, http.StatusInternalServerError, Response{
				Error: "Failed to get user: " + err.Error(),
			})
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, Response{
		Data: user,
	})
}
