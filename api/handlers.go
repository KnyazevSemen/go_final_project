package api

import (
	"errors"
	"log"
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
			writeJson(w, http.StatusBadRequest, map[string]string{
				"error": "неверный формат параметра 'now', ожидается ГГГГММДД",
			})
			return
		}
	}

	if dateStr == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{
			"error": "отсутствует обязательный параметр 'date'",
		})
		return
	}
	nextDate, err := NextDate(now, dateStr, repeat)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJson(w, http.StatusOK, map[string]string{"date": nextDate})
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	idParam := r.URL.Query().Get("id")
	if idParam == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "не указан идентификатор"})
		return
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "идентификатор должен быть числом"})
		return
	}

	task, err := db.GetTaskByID(id)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			log.Printf("doneTaskHandler: задача с ID=%d не найдена", id)
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			log.Printf("doneTaskHandler: ошибка получения задачи ID=%d: %v", id, err)
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": "внутренняя ошибка сервера"})
		}
		return
	}

	now := time.Now()

	if task.Repeat == "" {
		err = db.DeleteTask(task.ID)
		if err != nil {
			if errors.Is(err, db.ErrTaskNotFound) {
				log.Printf("doneTaskHandler: задача ID=%s уже удалена или не существует: %v", task.ID, err)
				writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
			} else {
				log.Printf("doneTaskHandler: ошибка удаления задачи ID=%s: %v", task.ID, err)
				writeJson(w, http.StatusInternalServerError, map[string]string{"error": "не удалось удалить задачу"})
			}
			return
		}
		writeJson(w, http.StatusOK, map[string]interface{}{})
		return
	}
	nextDate, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "ошибка расчёта следующей даты"})
		return
	}

	err = db.UpdateDateForTask(nextDate, task.ID)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			log.Printf("doneTaskHandler: задача ID=%s не найдена при обновлении даты: %v", task.ID, err)
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			log.Printf("doneTaskHandler: ошибка обновления даты для задачи ID=%s: %v", task.ID, err)
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": "не удалось обновить дату"})
		}
		return
	}

	writeJson(w, http.StatusOK, map[string]interface{}{})
}

func listTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.GetTasks(50)
	if err != nil {
		log.Printf("listTasksHandler: ошибка получения списка задач: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, http.StatusOK, TasksResp{Tasks: tasks})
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
