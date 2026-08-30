package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/KnyazevSemen/go_final_project/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.URL.Query().Get("now")
	dateStr := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(DateFormat, nowStr)

		if err != nil {
			http.Error(w, "неверный формат параметра 'now', ожидается ГГГГММДД", http.StatusBadRequest)
			return
		}
	}

	if dateStr == "" {
		http.Error(w, "отсутствует обязательный парметр 'date'", http.StatusBadRequest)
		return
	}
	nextDate, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(nextDate))
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	idParam := r.URL.Query().Get("id")
	if idParam == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]string{"error": "не указан идентификатор"})
		return
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		writeJson(w, map[string]string{"error": "идентификатор должен быть числом"})
		return
	}

	task, err := db.GetTaskByID(id)
	if err != nil {
		if err.Error() == "task not found" {
			writeJson(w, map[string]string{"error": "задача не найдена"})
		} else {
			writeJson(w, map[string]string{"error": "внутренняя ошибка сервера"})
		}
		return
	}

	now := time.Now()

	if task.Repeat == "" {
		err = db.DeleteTask(task.ID)
		if err != nil {
			if errors.Is(err, db.ErrTaskNotFound) {
				w.WriteHeader(http.StatusNotFound)
				writeJson(w, map[string]string{"error": "задача не найдена"})
			} else {
				w.WriteHeader(http.StatusInternalServerError)
				writeJson(w, map[string]string{"error": "не удалось удалить задачу"})
			}
			return
		}
		writeJson(w, map[string]interface{}{})
		return
	}
	nextDate, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]string{"error": "ошибка расчёта следующей даты"})
		return
	}

	err = db.UpdateDateForTask(nextDate, task.ID)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			w.WriteHeader(http.StatusNotFound)
			writeJson(w, map[string]string{"error": "задача не найдена"})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			writeJson(w, map[string]string{"error": "не удалось обновить дату"})
		}
		return
	}

	writeJson(w, map[string]interface{}{})
}

func listTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.GetTasks(50)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, TasksResp{Tasks: tasks})
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodPut:
		putTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		http.Error(w, `{"error":"метод не поддерживается"}`, http.StatusMethodNotAllowed)
	}
}
