package database

import "database/sql"

type UserModel struct {
	DB *sql.DB
}

type User struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"-"` // "-" 代表 JSON 序列化時會忽略這個欄位，保護隱私
}

// Insert 將新使用者存入資料庫
func (m *UserModel) Insert(user *User) error {
	query := `
		INSERT INTO users (name, email, password)
		VALUES ($1, $2, $3)
		RETURNING id`

	// 這裡的邏輯跟你的 Event 模型很像
	args := []any{user.Name, user.Email, user.Password}

	// 執行 SQL 並將產生的 ID 寫回 user.Id
	return m.DB.QueryRow(query, args...).Scan(&user.Id)
}

// GetByEmail 根據電子郵件取得使用者資料，這在登入時非常重要
func (m *UserModel) GetByEmail(email string) (*User, error) {
	query := `SELECT id, name, email, password FROM users WHERE email = $1`

	var user User
	err := m.DB.QueryRow(query, email).Scan(
		&user.Id,
		&user.Name,
		&user.Email,
		&user.Password,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
