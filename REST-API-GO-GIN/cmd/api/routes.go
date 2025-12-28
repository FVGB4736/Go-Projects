package main

import ( // 匯入需要的套件，類似 Java 的 import
	"net/http" // Go 標準庫的 HTTP 套件，用來處理 HTTP 請求和回應

	"github.com/gin-gonic/gin" // 匯入 Gin 框架，這是第三方套件，用來簡化 web 路由設定，類似 Java 的 Spring MVC
)

func (app *application) routes() http.Handler { // 定義一個方法 routes()，綁定在 Application 結構體上，回傳 http.Handler 介面
	// 這個方法用來設定應用程式的所有路由配置，回傳一個可以處理 HTTP 請求的 handler
	// 在 Java 中，這類似定義一個 Controller 或 Handler 方法
	g := gin.Default() // 建立一個預設的 Gin 引擎（engine），會自動加入 logger 和 recovery 中間件
	// logger 用來記錄請求日誌，recovery 用來處理 panic 錯誤，避免伺服器崩潰
	// 類似 Java Spring Boot 的預設 web 配置

	v1 := g.Group("/api/v1") // 建立一個路由群組，所有路由都會有 /api/v1 的前綴
	{
		v1.POST("/events", app.createEvent)
		v1.GET("/events", app.getAllEvents)
		v1.GET("/events/:id", app.getEvent)
		v1.PUT("/events/:id", app.updateEvent)
		v1.DELETE("/events/:id", app.deleteEvent)
	}

	return g // 回傳這個 Gin 引擎作為 http.Handler，讓主程式可以用來啟動伺服器
}
