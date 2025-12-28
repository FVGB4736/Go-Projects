package main

import (
	"net/http"
	"rest-api-in-gin/internal/database"
	"strconv"

	"github.com/gin-gonic/gin"
)

// createEvent 處理建立新事件的 POST 請求
// 對應路由：POST /api/v1/events
func (app *application) createEvent(c *gin.Context) {
	// 宣告一個變數，用來存放從請求 body 解析出來的 Event 資料
	var event database.Event

	// 將請求的 JSON body 自動綁定（解析）到 event 變數
	// &event 表示傳入指標，讓 Gin 可以修改 struct 內容
	if err := c.ShouldBindJSON(&event); err != nil {
		// gin.H 是快速建立 map[string]interface{} 的語法糖
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 呼叫模型層的 insert 方法，將 event 存入資料庫
	// insert 可能會把資料庫自動產生的 ID 寫回 event 結構
	err := app.models.Events.insert(&event)

	// 如果資料庫操作失敗
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event"})
		return
	}

	// 成功建立，回傳 HTTP 201 Created 並將新建的 event 資料回傳
	c.JSON(http.StatusCreated, event)
}

func (app *application) getEvent(c *gin.Context) {

	// 1. 從 URL 路徑中取得 ID 參數 (例如 /events/123)
	// 在 Java 中這類似於 @PathVariable("id")
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	// 2. 呼叫 Model 層取得資料
	// Go 習慣同時回傳資料與錯誤 (result, error)
	event, err := app.models.Events.Get(id)

	// 3. 處理「資料不存在」的情況
	// 在 Go 中，通常先判斷特定的業務邏輯錯誤
	if event == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return // 重要：必須 return，否則程式會繼續執行到第 46 行
	}

	// 4. 處理「資料庫或系統異常」
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return // 重要：報錯後必須停止後續行為
	}

	// 5. 成功取得資料，回傳 JSON 與 200 狀態碼
	// 類似 Java Spring 的 return ResponseEntity.ok(event)
	c.JSON(http.StatusOK, event)
}

func (app *application) getAllEvents(c *gin.Context) {
	// 1. 呼叫 Model 層取得所有資料
	// 在 Go 中，多筆資料通常回傳為 []*Event (物件指標的切片) 或 []Event
	events, err := app.models.Events.GetAll()

	// 2. 處理資料庫查詢錯誤
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法取得活動列表"})
		return
	}

	// 3. 處理空資料的情況
	// 在 Java 中可能是回傳空 List []，在 Go 中如果 events 為 nil，
	// c.JSON 預設會轉成 null。如果你希望前端拿到 []，可以做個小處理：
	if events == nil {
		events = []*Event{} // 初始化為長度 0 的空切片，確保 JSON 回傳 [] 而非 null
	}

	// 4. 回傳結果 (200 OK)
	c.JSON(http.StatusOK, events)
}

func (app *application) updateEvent(c *gin.Context) {
	// 1. 取得並轉換 ID
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	// 2. 查找現有的資料
	existingEvent, err := app.models.Events.Get(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查找時發生錯誤"})
		return
	}
	if existingEvent == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "找不到該活動"})
		return
	}

	// 3. 直接將 JSON 綁定到現有的指標物件上
	// 注意：這裡 existingEvent 本身就是指標，所以不需要加 &
	if err := c.ShouldBindJSON(existingEvent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的請求資料"})
		return
	}

	// 4. 確保 ID 不會被前端傳來的 JSON 惡意竄改
	existingEvent.ID = id

	// 5. 執行更新
	// 這裡加上了 := 因為 updatedEvent 是第一次出現
	updatedEvent, err := app.models.Events.Update(existingEvent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失敗"})
		return
	}

	c.JSON(http.StatusOK, updatedEvent)
}

func (app *application) deleteEvent(c *gin.Context) {
	// 1. 取得並轉換 ID (跟 Get/Update 邏輯一致)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的 ID 格式"})
		return
	}

	// 2. 檢查該資料是否存在
	// 這是為了避免對一個不存在的 ID 執行刪除，卻回傳「成功」的尷尬情況
	existingEvent, err := app.models.Events.Get(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查找資料時發生錯誤"})
		return
	}
	if existingEvent == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "找不到該活動，無法刪除"})
		return
	}

	// 3. 執行刪除動作
	err = app.models.Events.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "刪除失敗"})
		return
	}

	// 4. 回傳成功訊息
	// 刪除成功通常回傳 200 OK 並帶一段簡單訊息，或是回傳 204 No Content
	c.JSON(http.StatusOK, gin.H{"message": "活動已成功刪除"})
}
