package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"todo_list/internal/repository"
	"todo_list/internal/utils"
)

type Handler struct {
	repository *repository.Repository
}

type httpResult map[string]string

func New(repository *repository.Repository) *Handler {
	return &Handler{
		repository: repository,
	}
}

func (r *Handler) TaskHandler(res http.ResponseWriter, req *http.Request) {
	switch req.Method {
	// обработка других методов будет добавлена на следующих шагах
	case http.MethodPost:
		r.addTaskHandler(res, req)
	case http.MethodGet:
		r.getTaskHandler(res, req)
	case http.MethodPut:
		r.updateTaskHandler(res, req)
	case http.MethodDelete:
		r.deleteTaskHandler(res, req)
	}
}

func writeJson(res http.ResponseWriter, data any, statusCode int) {
	res.Header().Set("Content-Type", "application/json; charset=UTF-8")
	res.WriteHeader(statusCode)
	err := json.NewEncoder(res).Encode(data)
	if err != nil {
		http.Error(res, fmt.Sprintf("failed encoding to JSON: %v", err), http.StatusInternalServerError)
		return
	}
}

func checkDate(task *repository.Task) error {
	now := time.Now()
	nowDate := now.Format(utils.DateLayout)

	if strings.TrimSpace(task.Date) == "" {
		task.Date = nowDate
	}

	_, err := time.Parse(utils.DateLayout, task.Date)
	if err != nil {
		return fmt.Errorf("failed parse date: %w", err)
	}

	if strings.TrimSpace(task.Repeat) == "" {
		// До сегодняшней даты присваиваем сегодняшнюю дату
		if task.Date < nowDate {
			task.Date = nowDate
		}
		return nil
	}

	// Сегодняшняя дата
	if task.Date == nowDate {
		return nil
	}

	next, err := utils.NextDate(now, task.Date, task.Repeat)
	if err != nil {
		return fmt.Errorf("failed calculate next date: %w", err)
	}

	if task.Date < nowDate {
		// До сегодняшней даты присваиваем следующую дату из Repeat
		task.Date = next
	}

	return nil
}
