package main

import ( // 匯入需要的套件，類似 Java 的 import
	"net/http" // Go 標準庫的 HTTP 套件，用來處理 HTTP 請求和回應

	"github.com/gin-gonic/gin" // 匯入 Gin 框架，這是第三方套件，用來簡化 web 路由設定，類似 Java 的 Spring MVC

	_ "rest-api-in-gin/docs" // 這是剛產生的 docs 資料夾路徑，必須匿名匯入來註冊 Swagger 資訊

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (app *application) routes() http.Handler { // 定義一個方法 routes()，綁定在 Application 結構體上，回傳 http.Handler 介面
	// 這個方法用來設定應用程式的所有路由配置，回傳一個可以處理 HTTP 請求的 handler
	// 在 Java 中，這類似定義一個 Controller 或 Handler 方法
	g := gin.Default() // 建立一個預設的 Gin 引擎（engine），會自動加入 logger 和 recovery 中間件
	// logger 用來記錄請求日誌，recovery 用來處理 panic 錯誤，避免伺服器崩潰
	// 類似 Java Spring Boot 的預設 web 配置

	// Swagger 網頁路徑
	g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	v1 := g.Group("/api/v1") // 建立一個路由群組，所有路由都會有 /api/v1 的前綴
	{
		// --- 公開路由 (不需要登入) ---
		v1.POST("/auth/register", app.registerUser)
		v1.POST("/auth/login", app.login)

		// --- 受保護路由 (必須經過 authMiddleware 驗證) ---
		protected := v1.Group("")
		protected.Use(app.authMiddleware())
		{
			// 活動管理
			protected.POST("/events", app.createEvent)
			protected.GET("/events", app.getAllEvents)
			protected.GET("/events/:id", app.getEvent)
			protected.PUT("/events/:id", app.updateEvent)
			protected.DELETE("/events/:id", app.deleteEvent)

			// 報名管理
			protected.POST("/events/:id/attendees/:userId", app.addAttendeeToEvent)
			protected.GET("/events/:id/attendees", app.getAttendeesForEvent)
			protected.DELETE("/events/:id/attendees/:userId", app.deleteAttendeeFromEvent)
			protected.GET("/attendees/:id/events", app.getEventsByAttendee)
		}
	}

	return g
}
