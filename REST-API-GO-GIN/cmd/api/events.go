package main

import (
	"database/sql"
	"errors"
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
	err := app.models.Events.Insert(&event)

	if err != nil {
		// 【教學】資深工程師會在這裡印出詳細 log
		// 這樣你在終端機就能看到到底是 SQL 寫錯、還是資料表不存在
		app.logger.Println("資料庫新增失敗:", err)

		// 暫時將 err.Error() 傳回前端，這樣你在 PowerShell 就能看到具體原因
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create event",
			"details": err.Error(),
		})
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
		events = []*database.Event{} // 初始化為長度 0 的空切片，確保 JSON 回傳 [] 而非 null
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
	existingEvent.Id = id

	// 5. 執行更新
	// 修正：Update 函式只回傳 error。
	// 因為 err 已經在此函式上方宣告過，這裡改用 = 賦值，不再使用 :=
	err = app.models.Events.Update(existingEvent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失敗"})
		return
	}

	// 直接回傳 existingEvent，因為它本身就是指向 event 資料的指標，內容已更新
	c.JSON(http.StatusOK, existingEvent)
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

// addAttendeeToEvent 處理報名活動的請求
// 對應路由：POST /api/v1/events/:id/attendees/:userId
func (app *application) addAttendeeToEvent(c *gin.Context) {
	// 1. 從 URL 取得活動 ID 與 使用者 ID
	// Atoi 是 String to Int 的縮寫，將字串轉為整數
	eventId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的活動 ID"})
		return
	}

	userId, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的使用者 ID"})
		return
	}

	// 2. 建立 Attendee 結構體準備存入資料庫
	attendee := database.Attendee{
		EventId: eventId,
		UserId:  userId,
	}

	// 3. 呼叫 Model 層執行插入動作
	err = app.models.Attendees.Insert(&attendee)
	if err != nil {
		app.logger.Println("報名失敗:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "無法完成報名",
			"details": err.Error(),
		})
		return
	}

	// 4. 回傳成功訊息與報名資料 (201 Created)
	c.JSON(http.StatusCreated, attendee)
}

// getAttendeesForEvent 取得某個活動的所有報名者
// 對應路由：GET /api/v1/events/:id/attendees
func (app *application) getAttendeesForEvent(c *gin.Context) {
	// 1. 取得活動 ID
	eventId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的活動 ID"})
		return
	}

	// 2. 呼叫 Model 層取得清單
	attendees, err := app.models.Attendees.GetByEventId(eventId)
	if err != nil {
		app.logger.Println("取得報名名單失敗:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法取得報名名單"})
		return
	}

	// 3. 處理空名單 (確保回傳 [] 而非 null)
	if attendees == nil {
		attendees = []*database.Attendee{}
	}

	// 4. 回傳名單 (200 OK)
	c.JSON(http.StatusOK, attendees)
}

// deleteAttendeeFromEvent 取消使用者報名某個活動
// 對應路由：DELETE /api/v1/events/:id/attendees/:userId
func (app *application) deleteAttendeeFromEvent(c *gin.Context) {
	// 1. 取得兩個 ID 並檢查
	eventId, err := strconv.Atoi(c.Param("id"))
	userId, err2 := strconv.Atoi(c.Param("userId"))

	if err != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的 ID 參數"})
		return
	}

	// 2. 執行刪除
	err = app.models.Attendees.Delete(userId, eventId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "找不到報名紀錄"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "取消報名失敗"})
		return
	}

	// 3. 回傳 200 OK (或 204 No Content)
	c.JSON(http.StatusOK, gin.H{"message": "已成功取消報名"})
}

// getEventsByAttendee 取得「目前該使用者」報名的所有活動清單
// 對應路由：GET /api/v1/attendees/:id/events
func (app *application) getEventsByAttendee(c *gin.Context) {
	// 1. 取得使用者 ID (URL 上的 :id)
	userId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "無效的使用者 ID"})
		return
	}

	// 2. 查詢資料
	events, err := app.models.Attendees.GetEventsByUserId(userId)
	if err != nil {
		app.logger.Println("查詢個人活動清單失敗:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法取得清單"})
		return
	}

	// 3. 確保回傳 [] 而非 null
	if events == nil {
		events = []*database.Event{}
	}

	// 4. 回傳
	c.JSON(http.StatusOK, events)
}
