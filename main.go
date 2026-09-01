package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/KnyazevSemen/go_final_project/api"
	"github.com/KnyazevSemen/go_final_project/db"
)

func main() {

	dbFile := "scheduler.db"
	if err := db.Init(dbFile); err != nil {
		log.Fatalf("не удалось инициализировать БД: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("ошибка при закрытии БД: %v", err)
		}
	}()
	log.Printf("база данных готова: %s", dbFile)

	api.Init()

	port := "7540"
	addr := ":" + port

	webDir, err := filepath.Abs("web")
	if err != nil {
		log.Fatalf("не удалось получить абсолютный путь к web: %v", err)
	}

	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		log.Fatalf("папка web не найдена: %v", err)
	}

	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	log.Printf("сервер запущен на порту %s", addr)
	log.Println("открывай: http://localhost" + addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("ошибка запуска сервера: %v", err)
	}
}
