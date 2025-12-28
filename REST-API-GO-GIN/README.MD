## 開發快速啟動
1. 安裝 Air（只需一次）：
   go install github.com/air-verse/air@latest
2. 執行熱重載指令：
   air
   # 或傳統方式：go run .

## 生產建置
go build -o rest-api-go-gin
./rest-api-go-gin