package main

import (
	"github.com/Olzerq/go-final-project/config"
	"github.com/Olzerq/go-final-project/db"
	"github.com/Olzerq/go-final-project/pkg/api"
	"log"
	"net/http"
)

func main() {
	// Получем путь к файлу базы данных
	dbFilePath := config.GetDBFilePath()

	// Инициализируем БД
	err := db.Init(dbFilePath)
	if err != nil {
		log.Fatalf("Ошибка инициализации базы данных: %v", err)
	}
	defer db.Close()

	// Инициализируем API-обработчики
	api.Init()

	port := config.GetPort()
	webDir := config.GetWebDir()

	fileServer := http.FileServer(http.Dir(webDir))

	http.Handle("/", fileServer)
	// Формируем адрес сервера
	addr := ":" + port

	err = http.ListenAndServe(addr, nil)
	if err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}

}
