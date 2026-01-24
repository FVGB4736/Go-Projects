package main

import (
	"database/sql"
	"log"
	"rest-api-in-gin/internal/database"
	"rest-api-in-gin/internal/env"

	_ "github.com/joho/godotenv/autoload" // 自動載入 .env 檔案（匿名匯入，只執行 init()）
	_ "modernc.org/sqlite"                // 匯入純 Go 版 SQLite 驅動（不需要 CGO，適合 Windows 環境）
)

type application struct {
	port      int
	jwtSecret string
	models    database.Models
	logger    *log.Logger // 加入 Logger
}

// @title           REST API in Go Gin
// @version         1.0
// @description     這是一個使用 Gin 框架開發的 REST API 範例專案
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	db, err := sql.Open("sqlite", "./data.db")
	if err != nil {
		log.Fatal("Cannot open database:", err)
	}
	defer db.Close()

	models := database.NewModels(db)
	app := &application{
		port:      env.GetEnvInt("PORT", 8080),
		jwtSecret: env.GetEnvString("JWT_SECRET", "your_jwt_secret_key"),
		models:    models,
		logger:    log.Default(), // 使用預設 logger
	}

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}
}
