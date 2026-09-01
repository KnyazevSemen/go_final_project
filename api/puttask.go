package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/KnyazevSemen/go_final_project/db"
)

type TaskUpdateRequest struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func putTaskHandler(w http.ResponseWriter, r *http.Request) {
	var req TaskUpdateRequest

	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "ошибка десриализации JSON"})
		return
	}

	if req.ID == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "поле идентификатор задачи обязательное"})
		return
	}
	if req.Title == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "поле заголовок задачи обязательное"})
		return
	}
	if req.Date == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "поле дата создания задачи обязательное"})
		return
	}

	_, err := time.Parse(DateFormat, req.Date)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "неверный формат даты. Используйте YYYYMMDD"})
		return
	}

	_, err = strconv.Atoi(req.ID)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "идентификатор должен быть числом"})
		return
	}

	switch {
	case req.Repeat == "":
		break
	case req.Repeat == "y":
		break
	case strings.HasPrefix(req.Repeat, "d "):
		parts := strings.Split(req.Repeat, " ")
		if len(parts) != 2 || parts[0] != "d" {
			writeJson(w, http.StatusBadRequest, map[string]string{"error": "некорректный формат повторения задачи. Используйте 'y', 'd <число>' или без повторения"})
			return
		}
		_, err = strconv.Atoi(parts[1])
		if err != nil {
			writeJson(w, http.StatusBadRequest, map[string]string{"error": "после повторения 'd' должно идти число"})
			return
		}
	default:
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "недопустимое значение повторения задачи. Поддерживаются только 'y', 'd <число>' или без повторения"})
		return
	}

	task := &db.Task{
		ID:      req.ID,
		Date:    req.Date,
		Title:   req.Title,
		Comment: req.Comment,
		Repeat:  req.Repeat,
	}

	err = db.UpdateTask(task)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			log.Printf("putTaskHandler: задача с ID=%s не найдена", task.ID)
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			log.Printf("putTaskHandler: ошибка обновления задачи ID=%s: %v", task.ID, err)
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": "не удалось обновить задачу"})
		}
		return
	}

	writeJson(w, http.StatusOK, map[string]interface{}{})
}
