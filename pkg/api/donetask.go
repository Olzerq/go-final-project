package api

import (
	"github.com/Olzerq/go-final-project/pkg/db"
	"net/http"
	"time"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, map[string]string{"error": "Ошибка при удалении задачи: " + err.Error()})
			return
		}
	} else {
		now := time.Now()
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, map[string]string{"error": "Ошибка при расчете следующей даты: " + err.Error()})
			return
		}

		if err := db.UpdateDate(nextDate, id); err != nil {
			writeJSON(w, map[string]string{"error": "Ошибка при обновлении даты: " + err.Error()})
			return
		}
	}

	writeJSON(w, map[string]string{})
}
