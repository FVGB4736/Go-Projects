package main

import ( // 匯入標準庫（Go 無 Maven，go.mod 管理依賴）
	"fmt"
	"log"      // 標準日誌庫，類似 Java SLF4J Logger（自動印時間+檔案:行號）
	"net/http" // 標準 HTTP 伺服器庫，內建高性能（無需 Tomcat）
	"time"     // 標準時間庫，用來設定 timeout（time.Second = 1 秒）
)

// serve 方法：啟動 HTTP 伺服器（類似 Spring Boot 的 main() 裡的 webServer.start()）
// 參數：app *Application（你的應用程式結構體，包含 DB、port、routes 等）
// 回傳：error（Go 用 error 代替 Java Exception，呼叫方檢查 err != nil）
func (app *application) serve() error {
	// 建立 http.Server 結構體（像 Java HttpServer.Builder）
	// Addr: 監聽地址，fmt.Sprintf(": %d", app.port) 格式化字串（像 String.format(":%d", port)）
	// Handler: app.routes() 回傳 Gin 路由引擎（routes.go 的 gin.Default()）
	// IdleTimeout: 閒置連線存活時間（1 分鐘，TCP Keep-Alive，釋放資源）
	// ReadTimeout: 讀取請求超時（10 秒，防 client 傳大檔案卡住）
	// WriteTimeout: 寫入回應超時（30 秒，防 DB 查詢慢導致伺服器掛起）
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.port), // 動態 port，從 app.Port（可能是 8080）
		Handler:      app.routes(),                 // 綁定路由（GET /users → UserModel 處理）
		IdleTimeout:  time.Minute,                  // 類似 Java server.connection-timeout: 1m
		ReadTimeout:  10 * time.Second,             // 讀請求體超時（防 DDoS）
		WriteTimeout: 30 * time.Second,             // 寫 JSON 回應超時（你的 User{json:"id"}）
	}

	// 印啟動 log（終端機會顯示 "Starting server on port 8080"）
	// %d = 整數佔位符（像 Java {} 或 %d）
	log.Printf("Starting server on port %d", app.port)

	// 啟動伺服器：無限阻塞監聽 :8080（類似 tomcat.start()）
	// 會自動處理 graceful shutdown（Ctrl+C 時關閉連線）
	// 如果 port 被佔 → error = "bind: address already in use"（解決：kill 進程或換 port）
	return server.ListenAndServe() // 回傳 error（main.go 檢查：if err != nil { log.Fatal(err) }）
}
