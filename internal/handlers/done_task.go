package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"todo_list/internal/utils"
)

func (r *Handler) DoneTaskHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := req.FormValue("id")
	if id == "" {
		writeJson(res, httpResult{"error": "Id must be not empty"}, http.StatusInternalServerError)
		return
	}

	task, err := r.repository.GetTask(id)
	if err != nil {
		writeJson(res, httpResult{"error": fmt.Sprintf("Failed get task: %v", err)}, http.StatusInternalServerError)
		return
	}

	if strings.TrimSpace(task.Repeat) == "" {
		if err := r.repository.DeleteTask(id); err != nil {
			writeJson(res, httpResult{"error": "failed delete task: " + err.Error()}, http.StatusInternalServerError)
			return
		}

		writeJson(res, httpResult{}, http.StatusOK)
		return
	}

	taskDate, _ := time.Parse(utils.DateLayout, task.Date)

	next, err := utils.NextDate(taskDate, task.Date, task.Repeat)
	if err != nil {
		writeJson(res, httpResult{"error": "failed get next date: " + err.Error()}, http.StatusBadRequest)
		return
	}

	task.Date = next

	if err := r.repository.UpdateTask(task); err != nil {
		writeJson(res, httpResult{"error": "failed update task: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJson(res, httpResult{}, http.StatusOK)
}
