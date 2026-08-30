package api

import (
	"net/http"
	"strconv"

	"github.com/KnyazevSemen/go_final_project/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	writeJson(w, task)
}
