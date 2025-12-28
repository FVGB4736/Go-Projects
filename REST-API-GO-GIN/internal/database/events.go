package database

import (
	"context"
	"database/sql"
	"time"
)

type EventModel struct {
	DB *sql.DB
}

type Event struct {
	Id          int    `json:"id"`
	OwnerId     int    `json:"ownerId" binding:"required"` // 所屬用戶的 ID
	Name        string `json:"name" binding:"required" min:"1" max:"100"`
	Discription string `json:"discription" binding:"required" min:"1" max:"500"`
	Date        string `json:"date" binding:"required" example:"2023-12-31" format:"date"`
	location    string `json:"location" binding:"required" min:"1" max:"200"`
}

func (m *EventModel) Insert(event *Event) error {
	// 1. 設定 Context，限制這個資料庫操作必須在 3 秒內完成
	// context.Background() 建立一個空的根節點，WithTimeout 衍生出帶有時間限制的子節點
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	// 2. 確保函式執行結束前，呼叫 cancel() 釋放 Context 佔用的資源
	// defer 類似 Java 的 finally，保證一定會執行
	defer cancel()

	// 3. 定義 SQL 語句
	// 使用 $1, $2 (PostgreSQL) 或 ? (MySQL/SQLite) 作為佔位符，防止 SQL 注入
	query := `
		INSERT INTO events (owner_id, name, description, date, location)
		VALUES ($1, $2, $3, $4, $5)`

	// 4. 準備參數 (從傳進來的 event 指標中取值)
	args := []any{
		event.OwnerId,
		event.Name,
		event.Discription,
		event.Date,
		event.location,
	}

	// 5. 執行 SQL (使用 ExecContext 或 QueryRowContext)
	// 將 ctx 傳入，若超過 3 秒，此處會自動回傳 context deadline exceeded 錯誤
	// 執行 SQL 並處理回傳結果
	// 1. QueryRowContext: 執行 SQL 並預期只會回傳「一列」資料 (這裡用來拿 RETURNING id)
	// 2. args...: 使用展開運算子，將 Slice 打散成獨立的參數傳入
	// 3. .Scan(): 這是核心動作，負責將資料庫產生的值寫入變數
	err := m.DB.QueryRowContext(ctx, query, args...).Scan(&event.Id) // 重要：傳入 ID 的「地址」，讓 Scan 能夠直接修改 event 物件裡的 ID 欄位
	if err != nil {
		return err // 回傳錯誤給 Controller 處理
	}

	return nil
}
