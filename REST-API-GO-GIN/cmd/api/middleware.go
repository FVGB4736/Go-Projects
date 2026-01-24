package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// authMiddleware 是一個中介軟體，用來驗證請求中的 JWT 通行證
func (app *application) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 取得 Header 中的 Authorization
		// 標準格式是: Bearer <token>
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "請先登入系統"})
			c.Abort() // 阻斷請求，不讓它傳到後面的 Handler
			return
		}

		// 2. 切分字串，拿掉 "Bearer "
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "通行證格式不正確"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. 解析並驗證 Token
		// jwt.Parse 會執行三件事：1.解碼字串 2.呼叫匿名函式取得金鑰 3.比對簽名真偽
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// [安全性檢查]：驗證 Token 採用的加密演算法是否為我們指定的對稱加密 (HS256)
			// 防止駭客利用演算法切換攻擊來規避驗證
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			// 回傳我們的秘密金鑰，供 jwt.Parse 內部進行最後的簽名比對
			return []byte(app.jwtSecret), nil
		})

		// 4. 處理驗證失敗
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "通行證無效或已過期"})
			c.Abort()
			return
		}

		// 5. 驗證成功！從 Token 中把使用者 ID (sub) 抓出來
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "無法讀取通行證內容"})
			c.Abort()
			return
		}

		// 將 UserId 存入 Context 中，這就像在 Java 裡存入 Request Attribute
		// 這樣後面的 Handler 就可以知道是誰在發請求
		c.Set("userId", int(claims["sub"].(float64)))

		c.Next() // 驗證通過，交棒給下一個處理程序
	}
}
