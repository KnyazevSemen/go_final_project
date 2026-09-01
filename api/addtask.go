package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/KnyazevSemen/go_final_project/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "ошибка десриализации JSON"})
		return
	}

	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "не указан заголовок задачи"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		log.Printf("addTaskHandler: ошибка сохранения задачи (ID=%d): %v", id, err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "ошибка при сохранении задачи"})
		return
	}

	writeJson(w, http.StatusOK, map[string]string{"id": fmt.Sprintf("%d", id)})
}
