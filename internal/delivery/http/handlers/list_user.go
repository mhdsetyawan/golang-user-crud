package handlers

import (
	"net/http"
	"strconv"
)

func (h UserHandler) ListUser(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, totalPage, err := h.userUsecase.ListUser(r.Context(), page, limit)
	if err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, Response{
			Error: "Failed to list users",
		})
		return
	}

	writeJSONResponse(w, http.StatusOK, Response{
		Data: users,
		MetaData: MetaData{
			Page:      page,
			Limit:     limit,
			TotalPage: totalPage,
		},
	})
}
