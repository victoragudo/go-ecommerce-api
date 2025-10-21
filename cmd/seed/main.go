package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/joho/godotenv"
	"github.com/victoragudo/go-ecommerce-api/app/database"
	"github.com/victoragudo/go-ecommerce-api/pkg/logger"
)

func main() {
	logger.Init()

	if err := godotenv.Load(".env"); err != nil {
		slog.Error("Error loading .env file", "error", err)
		os.Exit(1)
	}

	db, closeFunc := database.New(
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_PORT"),
	)
	defer closeFunc()

	dir := os.Getenv("POSTGRES_SQL_DIR")
	files, err := os.ReadDir(dir)
	if err != nil {
		slog.Error("reading directory failed", "error", err)
		os.Exit(1)
	}

	var sqlFiles []os.DirEntry
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			sqlFiles = append(sqlFiles, file)
		}
	}
	sort.Slice(sqlFiles, func(i, j int) bool {
		return sqlFiles[i].Name() < sqlFiles[j].Name()
	})

	for _, file := range sqlFiles {
		path := filepath.Join(dir, file.Name())

		content, err := os.ReadFile(path)
		if err != nil {
			slog.Error("reading file failed", "file", file.Name(), "error", err)
			continue
		}

		sql := string(content)
		if err := db.Exec(sql).Error; err != nil {
			slog.Error("executing sql failed", "file", file.Name(), "error", err)
			return
		}

		slog.Info("Executed SQL file successfully", "file", file.Name())
	}
}
