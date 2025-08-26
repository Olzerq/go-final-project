package api

import (
	"github.com/Olzerq/go-final-project/pkg/db"
	"net/http"
	"time"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, map[string]string{"error": "Ошибка при удалении задачи: " + err.Error()}, http.StatusInternalServerError)
			return
		}
	} else {
		now := time.Now()
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, map[string]string{"error": "Ошибка при расчете следующей даты: " + err.Error()}, http.StatusInternalServerError)
			return
		}

		if err := db.UpdateDate(nextDate, id); err != nil {
			writeJSON(w, map[string]string{"error": "Ошибка при обновлении даты: " + err.Error()}, http.StatusInternalServerError)
			return
		}
	}

	writeJSON(w, map[string]string{}, http.StatusOK)
}
