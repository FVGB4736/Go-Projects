package database

import "database/sql"

type AttendeeModel struct {
	DB *sql.DB
}

type Attendee struct {
	Id      int `json:"id"`
	UserId  int `json:"userId"` // 所屬用戶的 ID
	EventId int `json:"eventId"`
}

// Insert 將報名資訊存入資料庫
func (m *AttendeeModel) Insert(attendee *Attendee) error {
	query := `INSERT INTO attendees (user_id, event_id) VALUES ($1, $2) RETURNING id`
	return m.DB.QueryRow(query, attendee.UserId, attendee.EventId).Scan(&attendee.Id)
}

// GetByEventId 取得特定活動的所有報名者資訊
func (m *AttendeeModel) GetByEventId(eventId int) ([]*Attendee, error) {
	query := `SELECT id, user_id, event_id FROM attendees WHERE event_id = $1`
	rows, err := m.DB.Query(query, eventId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attendees []*Attendee
	for rows.Next() {
		var a Attendee
		if err := rows.Scan(&a.Id, &a.UserId, &a.EventId); err != nil {
			return nil, err
		}
		attendees = append(attendees, &a)
	}
	return attendees, nil
}

// Delete 移除報名紀錄 (取消報名)
func (m *AttendeeModel) Delete(userId, eventId int) error {
	query := `DELETE FROM attendees WHERE user_id = $1 AND event_id = $2`
	result, err := m.DB.Exec(query, userId, eventId)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// GetEventsByUserId 查詢特定的使用者報名的所有活動內容
// 這是在 Go 中處理多表關連 (JOIN) 的標準寫法
func (m *AttendeeModel) GetEventsByUserId(userId int) ([]*Event, error) {
	// 使用 JOIN 同時從 events 表抓取活動詳情
	query := `
		SELECT e.id, e.owner_id, e.name, e.description, e.date, e.location
		FROM events e
		JOIN attendees a ON e.id = a.event_id
		WHERE a.user_id = $1`

	rows, err := m.DB.Query(query, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*Event
	for rows.Next() {
		var e Event
		err := rows.Scan(&e.Id, &e.OwnerId, &e.Name, &e.Discription, &e.Date, &e.Location)
		if err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, nil
}
