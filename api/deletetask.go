package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/KnyazevSemen/go_final_project/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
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
			log.Printf("deleteTaskHandler: задача с ID=%d не найдена", id)
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			log.Printf("deleteTaskHandler: ошибка получения задачи ID=%d: %v", id, err)
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": "внутренняя ошибка сервера"})
		}
		return
	}

	err = db.DeleteTask(task.ID)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			log.Printf("deleteTaskHandler: задача ID=%s уже удалена или не существует: %v", task.ID, err)
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			log.Printf("deleteTaskHandler: ошибка удаления задачи ID=%s: %v", task.ID, err)
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": "не удалось удалить задачу"})
		}
		return
	}

	writeJson(w, http.StatusOK, map[string]interface{}{})
}
