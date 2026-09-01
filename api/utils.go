package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/KnyazevSemen/go_final_project/db"
)

func writeJson(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, `{"error":"внутренняя ошибка сервера"}`, http.StatusInternalServerError)
	}
}

func afterNow(today time.Time, t time.Time) bool {
	return t.Before(today)
}

func checkDate(task *db.Task) error {
	now := truncateToDate(time.Now().UTC())

	if task.Date == "" {
		task.Date = now.Format(DateFormat)
	}

	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("дата указана в неверном формате")
	}

	var nextDateStr string

	if task.Repeat != "" {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("некорректное правило повторения")
		}
		nextDateStr = next
	}

	if afterNow(now, t) {
		if task.Repeat == "" {
			task.Date = now.Format(DateFormat)
		} else {
			task.Date = nextDateStr
		}
	}

	return nil
}

func truncateToDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
