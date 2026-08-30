package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/KnyazevSemen/go_final_project/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	idParam := r.URL.Query().Get("id")
	if idParam == "" {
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
}
