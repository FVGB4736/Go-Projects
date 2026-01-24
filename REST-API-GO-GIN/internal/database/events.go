package database

import (
	"context"
	"database/sql"
	"errors"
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
	Location    string `json:"location" binding:"required" min:"1" max:"200"`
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
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	// 4. 準備參數 (從傳進來的 event 指標中取值)
	args := []any{
		event.OwnerId,
		event.Name,
		event.Discription,
		event.Date,
		event.Location,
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

func (m *EventModel) GetAll() ([]*Event, error) {
	// 1. 設定 Context，限制查詢必須在 3 秒內完成
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 2. 定義 SQL 語句
	query := `
        SELECT id, owner_id, name, description, date, location 
        FROM events`

	// 3. 執行查詢 (使用 QueryContext 會回傳多列資料)
	// 這裡類似 Java 的 stmt.executeQuery()，會拿到一個 rows 游標
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}

	// 4. 重要：必須在函式結束前關閉 rows，釋放資料庫連接池的資源
	// 就像 Java 在 finally 區塊關閉 ResultSet
	defer rows.Close()

	// 5. 初始化一個切片 (Slice)，準備存放結果 (類似 Java 的 ArrayList<Event>)
	var events []*Event

	// 6. 疊代結果集
	// 每次呼叫 Next() 會將游標移動到下一行，直到沒有資料回傳 false
	for rows.Next() {
		// 先建立一個空的 event 指標來存放這一行的資料
		var event Event

		// 使用 Scan 將資料庫欄位映射到結構體屬性中
		// 注意：Scan 的參數順序必須與 SQL 語句中 SELECT 的欄位順序完全一致
		err := rows.Scan(
			&event.Id,
			&event.OwnerId,
			&event.Name,
			&event.Discription,
			&event.Date,
			&event.Location,
		)
		if err != nil {
			return nil, err
		}

		// 將填充好資料的 event 加入到 events 切片中 (類似 List.add())
		events = append(events, &event)
	}

	// 7. 迴圈結束後，最後檢查一次讀取過程中是否有發生錯誤 (這是 Go 的標準做法)
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (m *EventModel) Get(id int) (*Event, error) {
	// 1. 設定 Context，限制查詢必須在 3 秒內完成
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 2. 定義 SQL 語句 (使用 $1 作為 ID 佔位符)
	query := `
        SELECT id, owner_id, name, description, date, location 
        FROM events 
        WHERE id = $1`

	// 3. 建立一個結構體變數來接收資料
	var event Event

	// 4. 執行查詢並映射欄位
	// QueryRowContext 會回傳 *Row，它將 Scan 串接在後面上方直接執行
	err := m.DB.QueryRowContext(ctx, query, id).Scan(
		&event.Id,
		&event.OwnerId,
		&event.Name,
		&event.Discription,
		&event.Date,
		&event.Location,
	)

	// 5. 錯誤處理 (這是最重要的一步)
	if err != nil {
		// 如果找不到資料，Go 的標準庫會回傳 sql.ErrNoRows 錯誤
		// 這類似 Java 丟出 EmptyResultDataAccessException
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // 或者你可以回傳一個自定義的 "NotFound" 錯誤
		}
		return nil, err // 其他資料庫連線或 SQL 語法錯誤
	}

	// 6. 回傳結果的指標
	return &event, nil
}

func (m *EventModel) Update(event *Event) error {
	// 1. 設定 Context，限制在 3 秒內完成
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 2. 定義 SQL 語句
	// 注意：最後必須加上 WHERE id = $6，否則會更新到全表的資料！
	query := `
        UPDATE events
        SET owner_id = $1, name = $2, description = $3, date = $4, location = $5
        WHERE id = $6`

	// 3. 準備參數 (順序必須與 SQL 佔位符一致)
	args := []any{
		event.OwnerId,
		event.Name,
		event.Discription,
		event.Date,
		event.Location,
		event.Id, // 對應 $6
	}

	// 4. 執行 SQL
	// 使用 ExecContext 而不是 QueryRow，因為我們不需要回傳資料列
	// 這類似 Java 的 stmt.executeUpdate()
	result, err := m.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	// 5. 檢查影響的列數 (RowsAffected)
	// 這是為了處理：SQL 語法正確，但資料庫裡根本沒這筆 ID 的情況
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		// 類似 Java 丟出一個自定義的 RecordNotFoundException
		return errors.New("update failed: no record found with the given ID")
	}

	return nil
}

func (m *EventModel) Delete(id int) error {
	// 1. 設定 Context，限制在 3 秒內完成
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 2. 定義 SQL 語句
	query := `DELETE FROM events WHERE id = $1`

	// 3. 執行 SQL
	// 使用 ExecContext，因為我們只需要執行命令，不需要回傳資料列
	result, err := m.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	// 4. 檢查影響的列數 (RowsAffected)
	// 這一步在 Go 中很常見，用來確認是否真的有刪除到資料
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		// 如果影響列數為 0，表示資料庫裡本來就沒有這筆 ID
		// 根據業務需求，你可以選擇回傳錯誤，或是當作沒事發生（Idempotent）
		return errors.New("delete failed: no record found with the given ID")
	}

	return nil
}
