package main

import (
	"buildtask_manager/db"
	"buildtask_manager/handlers"
	"fmt"
	"log"
	"net/http"
)

func main() {
	db.Init()
	db.RunMigrations()

	http.HandleFunc("/auth/login", handlers.LoginHandler)
	http.HandleFunc("/projects", handlers.ProjectsHandler)
	http.HandleFunc("/defects", handlers.DefectsHandler)

	fmt.Println("🚀 Сервер запущен на :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
