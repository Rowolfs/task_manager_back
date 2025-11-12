package db

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"github.com/joho/godotenv"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

)

func RunMigrations() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	root, _ := os.Getwd()
	migrationsPath := filepath.Join(root, "db", "migrations")

	// если запускаем тест из подпапки (handlers/ и т.д.) — поднимемся вверх
	if !fileExists(filepath.Join(migrationsPath, "0001_init.up.sql")) {
		migrationsPath = filepath.Join("..", "db", "migrations")
	}

	
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	m, err := migrate.New(
		"file://"+migrationsPath,
		connStr,
	)
	if err != nil {
		log.Fatalf("Ошибка создания мигратора: %v", err)
	}

	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			fmt.Println("✅ Миграции уже применены, изменений нет")
		} else {
			log.Fatalf("Ошибка применения миграций: %v", err)
		}
	} else {
		fmt.Println("✅ Миграции успешно применены")
	}

	m.Close()
}
