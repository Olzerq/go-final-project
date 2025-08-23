package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	DateFormat = "20060102"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	// Проверка на  пустое правило
	if repeat == "" {
		return "", errors.New("правило повторения не указано")
	}

	// Разбор исходной даты
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректный формат даты: %v", err)
	}

	// Разбор правила повторения
	parts := strings.Split(repeat, " ")
	rule := parts[0]

	//проверяем что дата больше чем сегодня игнорируя время
	afterNow := func(date, now time.Time) bool {
		y1, m1, d1 := date.Date()
		y2, m2, d2 := now.Date()
		return y1 > y2 || (y1 == y2 && m1 > m2) || (y1 == y2 && m1 == m2 && d1 > d2)
	}
	switch rule {
	case "d":
		// Правило d - выполняется с определенным интервалом дней
		if len(parts) != 2 {
			return "", errors.New("неверный формат правила d: требуется указать количество дней\n")
		}

		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("некорректное количество дней: %v", err)
		}

		if interval < 1 || interval > 400 {
			return "", errors.New("интервал дней должен быть от 1 до 400")
		}

		// Вычисляем следующую дату
		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
	case "y":
		// Правило y - ежегодно
		if len(parts) != 1 {
			return "", errors.New("неверный формат правила y: не требуется дополнительных параметров")
		}

		// Вычисляем следующую дату
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
	case "w":
		// Правило w - в дни недели
		if len(parts) != 2 {
			return "", errors.New("неверный формат правила w: требуется указать дни недели")
		}

		// Разбираем дни недели
		weekdays := strings.Split(parts[1], ",")
		if len(weekdays) == 0 {
			return "", errors.New("не указаны дни недели")
		}

		// Создаем массив допустимых дней недели
		validWeekdays := make([]int, 0, len(weekdays))
		for _, day := range weekdays {
			wd, err := strconv.Atoi(day)
			if err != nil || wd < 1 || wd > 7 {
				return "", fmt.Errorf("некорректный день недели '%s': должен быть от 1 до 7", day)
			}
			validWeekdays = append(validWeekdays, wd)
		}

		// Вычисляем следующую дату
		for {
			date = date.AddDate(0, 0, 1)
			goWeekday := int(date.Weekday())
			ourWeekday := (goWeekday+6)%7 + 1

			for _, wd := range validWeekdays {
				if ourWeekday == wd && afterNow(date, now) {
					return date.Format(DateFormat), nil
				}
			}
		}
	case "m":
		// Правило m повторение в определнный день месяца или в определенные дни определенных месяцев
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("неверный формат правила m: требуется указать дни месяца и опционально месяцы")
		}
		// разбираем дни месяца
		dayStrs := strings.Split(parts[1], ",")
		if len(dayStrs) == 0 {
			return "", errors.New("не указаны дни месяца")
		}

		// Создаем массив допустимых дней месяца
		monthDays := make([]int, 0, len(dayStrs))
		for _, dayStr := range dayStrs {
			day, err := strconv.Atoi(dayStr)
			if err != nil || (day > 31 || day < -2 || day == 0) {
				return "", fmt.Errorf("некорректный день месяца '%s': должен быть от 1 до 31 или -1, -2", dayStr)
			}
			monthDays = append(monthDays, day)
		}

		//разбираем месяцы
		var months []int
		if len(parts) == 3 {
			monthStrs := strings.Split(parts[2], ",")
			for _, monthStr := range monthStrs {
				month, err := strconv.Atoi(monthStr)
				if err != nil || month < 1 || month > 12 {
					return "", fmt.Errorf("некорректный месяц '%s': должен быть от 1 до 12", monthStr)
				}
				months = append(months, month)
			}
		}
		isValidDate := func(date time.Time) bool {
			day := date.Day()
			month := int(date.Month())

			// Проверка для последнего или предпоследнего дня месяца
			lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()

			dayValid := false
			for _, d := range monthDays {
				if d > 0 && d == day {
					dayValid = true
					break
				} else if d == -1 && day == lastDay {
					dayValid = true
					break
				} else if d == -2 && day == lastDay-1 {
					dayValid = true
					break
				}
			}
			if !dayValid {
				return false
			}
			if len(months) == 0 {
				return true
			}
			for _, m := range months {
				if m == month {
					return true
				}
			}
			return false
		}

		startYear, startMonth, _ := date.Date()

		date = time.Date(startYear, startMonth, 1, 0, 0, 0, 0, time.UTC)

		for i := 0; i < 1000; i++ {
			if isValidDate(date) && afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
			date = date.AddDate(0, 0, 1)
		}

		return "", errors.New("не удалось найти подходящую дату")
	default:
		return "", fmt.Errorf("неподдерживаемый формат правила: '%s'", rule)
	}
	return date.Format(DateFormat), nil
}

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	// получаем параметр запроса
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeatRule := r.FormValue("repeat")

	// Проверяем наличие обязательных параметров
	if dateStr == "" {
		http.Error(w, "Параметр 'date' обязателен", http.StatusBadRequest)
		return
	}
	if repeatRule == "" {
		http.Error(w, "Параметр 'repeat' обязателен", http.StatusBadRequest)
		return
	}

	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, fmt.Sprintf("Некорректный формат даты 'now': %v", err), http.StatusBadRequest)
			return
		}
	}
	nextDate, err := NextDate(now, dateStr, repeatRule)
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка вычисления следующей даты: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(nextDate))

}
