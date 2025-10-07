package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"todo_list/internal/repository"
)

func (r *Handler) addTaskHandler(res http.ResponseWriter, req *http.Request) {
	var task repository.Task

	if err := json.NewDecoder(req.Body).Decode(&task); err != nil {
		writeJson(res, httpResult{"error": fmt.Sprintf("Failed decode data: %v", err)}, http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeJson(res, httpResult{"error": "Title must be not empty"}, http.StatusBadRequest)
		return
	}

	if err := checkDate(&task); err != nil {
		writeJson(res, httpResult{"error": fmt.Sprintf("Failed check date: %v", err)}, http.StatusBadRequest)
		return
	}

	id, err := r.repository.AddTask(&task)
	if err != nil {
		writeJson(res, httpResult{"error": fmt.Sprintf("Failed add task in database: %v", err)}, http.StatusInternalServerError)
		return
	}

	writeJson(res, httpResult{"id": strconv.FormatInt(id, 10)}, http.StatusOK)
}
