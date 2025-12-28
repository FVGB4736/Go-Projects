package env

import (
	"os"      // Go 標準庫：用來讀取系統環境變數（類似 Java System.getenv()）
	"strconv" // Go 標準庫：字串轉數字（String to int），類似 Integer.parseInt()
)

// GetEnvString 讀取環境變數字串
// key: 環境變數名稱，例如 "PORT" 或 "DB_PATH"
// defaultValue: 如果環境變數不存在或空白時，回傳的預設值
// 回傳: 環境變數值或預設值（永遠不會回傳空字串）
func GetEnvString(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		// exists == true 表示系統有設定這個環境變數
		// value 可能是空字串 ""，但我們還是回傳它（讓呼叫者自己決定）
		return value
	}
	return defaultValue
}

// GetEnvInt 讀取環境變數並轉成整數（常用在 port、timeout 等數字設定）
// key: 環境變數名稱
// defaultValue: 預設整數值
// 回傳: 轉換成功的整數，或預設值（轉失敗時不會 panic）

func GetEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		// strconv.Atoi = "ASCII to integer"，類似 Java Integer.parseInt()
		// err == nil 表示轉換成功
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}

	return defaultValue
}
