package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Olzerq/go-final-project/pkg/db"
	"net/http"
	"time"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка десериализации JSON: " + err.Error()}, http.StatusBadRequest)
		return
	}
	// Проверяем наличие заголовка
	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}
	// Проверяем дату
	if err := checkAndAdjustDate(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	// Добавляем задачу в БД
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка при добавлении задачи: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]string{"id": fmt.Sprintf("%d", id)}, http.StatusOK)
}
func afterNow(taskDate time.Time, now time.Time) bool {
	taskDate = taskDate.Truncate(24 * time.Hour)
	now = now.Truncate(24 * time.Hour)
	return taskDate.After(now) || taskDate.Equal(now)
}

func checkAndAdjustDate(task *db.Task) error {
	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format("20060102")
		return nil
	}

	t, err := time.Parse("20060102", task.Date)
	if err != nil {
		return errors.New("Дата должна быть указана в формате YYYYMMDD")
	}
	t = t.Truncate(24 * time.Hour)

	if task.Repeat != "" {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return errors.New("Некорректное правило повторения: " + err.Error())
		}
		if !afterNow(t, now) {
			task.Date = next
		}

	} else {
		// Если дата в прошлом и нет правила повторения, используем текущую дату
		if !afterNow(t, now) {
			task.Date = now.Format("20060102")
		}
	}
	return nil
}
