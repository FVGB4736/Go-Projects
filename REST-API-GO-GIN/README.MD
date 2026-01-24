# REST-API-GO-GIN：活動管理系統範例

這是一個基於 Go 語言與 Gin 框架開發的 RESTful API 專案。本專案旨在提供一個具備使用者認證、活動管理及報名系統的後端範本，特別適合熟悉 Java Spring 的開發者轉入 Go 語言時參考。

---

## 🚀 專案技術棧 (Technology Stack)

本專案選用的技術均為 Go 生態系中的佼佼者，並與 Java 常用套件進行類比：

| 技術項目 | 所屬套件 | Java 世界對照 | 說明 |
| :--- | :--- | :--- | :--- |
| **程式語言** | Go (Golang) | Java | 具備高性能、靜態型別與強大併發處理能力的語言。 |
| **Web 框架** | [Gin Gonic](https://github.com/gin-gonic/gin) | Spring MVC | 極輕量且快速的 Web 框架，負責路由與 HTTP 處理。 |
| **資料庫** | SQLite | H2 / SQLite | 使用純 Go 驅動，適合本機開發與輕量應用。 |
| **資料庫遷移** | [golang-migrate](https://github.com/golang-migrate/migrate) | Flyway / Liquibase | 結構化管理資料庫版號，保證環境一致性。 |
| **身分驗證** | JWT (v5) | Spring Security JWT | 透過 Token 實作無狀態 (Stateless) 認證。 |
| **密碼加密** | Bcrypt | BCryptPasswordEncoder | 工業級的密碼雜湊加密算法。 |
| **API 文件** | Swaggo (Swagger) | Springdoc OpenAPI | 自動化產生具備互動測試功能的 API 說明文件。 |

---

## 🏗️ 專案架構 (Project Architecture)

專案遵循 Go 的標準佈局，清晰劃分了各個職責層級：

```text
REST-API-GO-GIN/
├── cmd/
│   ├── api/            # 控制層 (Controller Layer)
│   │   ├── main.go     # 應用入口與依賴注入 (IOC)
│   │   ├── routes.go   # 路由定義 (RequestMapping)
│   │   ├── auth.go     # 認證相關 Handler
│   │   ├── events.go   # 活動與報名 Handler
│   │   └── middleware.go # 中介軟體 (Filter/Interceptor)
│   └── migrate/        # 資料庫工具入口
├── internal/           # 內部邏輯層 (受保護，外部不可 import)
│   ├── database/       # 模型層 (DAO/Repository Layer)
│   │   ├── users.go    # 使用者資料操作
│   │   ├── events.go   # 活動資料操作
│   │   └── attendees.go # 報名資料操作
│   └── env/            # 環境變數載入工具
├── docs/               # Swagger 自動產生的文件 (不要手改)
├── cmd/migrate/migrations/ # 資料庫遷移腳本 (SQL 變更歷史)
├── .env                # 本機環境配置
└── data.db             # 實際儲存資料的 SQLite 檔案
```

---

## 💡 程式碼開發觀念 (Key Concepts)

身為從 Java 轉過來的開發者，請注意以下 Go 語言特有的設計思維：

1.  **Handler 與 Context**：
    Gin 的 `c *gin.Context` 貫穿了整個請求生命週期，類似 Java 的 `HttpServletRequest` 與 `Response` 的合體。

2.  **Explicit Error Handling**：
    Go 不使用 `try-catch`。你會在代碼中頻繁看到 `if err != nil`。這是為了讓工程師明確處理每一種錯誤情況，而非仰賴全域異常攔截器。

3.  **JSON 序列化與標籤**：
    在 Go 中，透過 Struct Tags（例如 `json:"id"`）來定義物件與 JSON 之間的轉換規則，類似 Java 的 `@JsonProperty`。

4.  **Middleware 攔截機制**：
    中介軟體透過 `c.Next()` 切換到下一個 Handler，或透過 `c.Abort()` 提前中斷請求。

---

## 🛠️ 下載與運行 (Getting Started)

1.  **安裝依賴**：
    ```bash
    go mod tidy
    ```
2.  **執行資料庫遷移 (Migrations)**：
    ```bash
    go run ./cmd/migrate
    ```
3.  **啟動應用程式**：
    ```bash
    go run ./cmd/api
    ```
4.  **查看 Swagger 文件**：
    瀏覽器打開：[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

---

## 🧪 API 測試範例 (PowerShell)

### 1. 使用者認證

#### A. 註冊新帳號
```powershell
# 1. 定義使用者資料
$body = @{
    name = "張小明"
    email = "ming2@example.com"
    password = "password123"
} | ConvertTo-Json -Compress

# 2. 發送請求 (指定 UTF-8 編碼確保中文正常)
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/register" `
                  -Method Post `
                  -Body ([System.Text.Encoding]::UTF8.GetBytes($body)) `
                  -ContentType "application/json; charset=utf-8"
```

#### B. 登入並取得 Token
```powershell
$loginBody = @{
    email = "ming2@example.com"
    password = "password123"
} | ConvertTo-Json -Compress

Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" `
                  -Method Post `
                  -Body ([System.Text.Encoding]::UTF8.GetBytes($loginBody)) `
                  -ContentType "application/json; charset=utf-8"
```

### 2. 活動與報名 (需帶入 Token)

#### A. 建立新活動
```powershell
$myToken = "【貼上你登入拿到的 Token】"
$eventBody = @{
    name = "Go 語言讀書會"
    discription = "學習 Gin 框架與資料來源操作"
    date = "2026-02-01"
    location = "台北辦公室"
} | ConvertTo-Json -Compress

Invoke-RestMethod -Uri "http://localhost:8080/api/v1/events" `
                  -Method Post `
                  -Headers @{ "Authorization" = "Bearer $myToken" } `
                  -Body ([System.Text.Encoding]::UTF8.GetBytes($eventBody)) `
                  -ContentType "application/json; charset=utf-8"
```

#### B. 取得所有活動
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/events" `
                  -Method Get `
                  -Headers @{ "Authorization" = "Bearer $myToken" }
```