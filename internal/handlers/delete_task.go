package handlers

import (
	"fmt"
	"net/http"
)

func (r *Handler) deleteTaskHandler(res http.ResponseWriter, req *http.Request) {
	id := req.FormValue("id")
	if id == "" {
		writeJson(res, httpResult{"error": "Id must be not empty"}, http.StatusInternalServerError)
		return
	}

	if err := r.repository.DeleteTask(id); err != nil {
		writeJson(res, httpResult{"error": fmt.Sprintf("Failed delete task: %v", err)}, http.StatusInternalServerError)
		return
	}

	writeJson(res, httpResult{}, http.StatusOK)
}
