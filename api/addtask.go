package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/KnyazevSemen/go_final_project/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "ошибка десриализации JSON"})
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "не указан заголовок задачи"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": "ошибка при сохранении задачи"})
		return
	}

	writeJson(w, map[string]string{"id": fmt.Sprintf("%d", id)})
}
