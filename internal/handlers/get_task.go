package handlers

import (
	"fmt"
	"net/http"

	"todo_list/internal/repository"
)

type TasksResp struct {
	Tasks []*repository.Task `json:"tasks"`
}

func (r *Handler) TasksHandler(res http.ResponseWriter, _ *http.Request) {
	tasks, err := r.repository.Tasks(50) // в параметре максимальное количество записей
	if err != nil {
		writeJson(res, httpResult{"error": fmt.Sprintf("Failed get tasks: %v", err)}, http.StatusInternalServerError)
		return
	}
	writeJson(res, TasksResp{Tasks: tasks}, http.StatusOK)
}

func (r *Handler) getTaskHandler(res http.ResponseWriter, req *http.Request) {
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
	writeJson(res, task, http.StatusOK)
}
