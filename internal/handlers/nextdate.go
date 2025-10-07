package handlers

import (
	"fmt"
	"net/http"
	"time"

	"todo_list/internal/utils"
)

func (r *Handler) NextDayHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, fmt.Sprint("The server does not support the method", req.Method), http.StatusInternalServerError)
		return
	}

	now := time.Now()
	nowParam := req.FormValue("now")
	if nowParam != "" {
		parsedTime, err := time.Parse(utils.DateLayout, nowParam)
		if err != nil {
			http.Error(res, fmt.Sprintf("Error parsing time: %v", err), http.StatusBadRequest)
			return
		}
		now = parsedTime
	}

	dateParam := req.FormValue("date")
	repeatParam := req.FormValue("repeat")

	s, err := utils.NextDate(now, dateParam, repeatParam)
	if err != nil {
		http.Error(res, fmt.Sprintf("Failed to calculate next date: %v", err), http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "text/html; charset=utf-8")
	res.WriteHeader(http.StatusOK)
	res.Write([]byte(s))
}
