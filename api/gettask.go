package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/KnyazevSemen/go_final_project/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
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
			log.Printf("getTaskHandler: задача с ID=%d не найдена", id)
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			log.Printf("getTaskHandler: ошибка получения задачи ID=%d: %v", id, err)
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": "внутренняя ошибка сервера"})
		}
		return
	}

	writeJson(w, http.StatusOK, task)
}
