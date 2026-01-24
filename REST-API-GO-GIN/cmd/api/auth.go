package main

import (
	"net/http"
	"rest-api-in-gin/internal/database"

	"time" // 加入 time 用於設定過期時間

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5" // 加入 JWT 套件
	"golang.org/x/crypto/bcrypt"
)

// generateToken 負責產生一張包含使用者 ID 的通行證 (JWT)
func (app *application) generateToken(userID int) (string, error) {
	// 1. 定義通行證的內容 (Claims)
	// sub: 誰持有的 (userID)
	// exp: 什麼時候過期 (我們設定 24 小時後)
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat": time.Now().Unix(), // 簽發時間
	}

	// 2. 選擇加密演算法並建立 token 物件
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 3. 使用我們在 .env 裡設定的 JWT_SECRET 進行數位簽章
	return token.SignedString([]byte(app.jwtSecret))
}

// registerRequest 定義了註冊請求的資料結構
// ... (保持原本註釋) ...
type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required,min=2"`
}

// registerUser 處理使用者註冊
// @Summary      使用者註冊
// @Description  建立新的使用者帳號，密碼會經過 bcrypt 加密儲存
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      registerRequest  true  "註冊資料"
// @Success      200      {object}  map[string]interface{} "註冊成功訊息"
// @Failure      400      {object}  map[string]string      "無效的輸入資料"
// @Failure      500      {object}  map[string]string      "伺服器內部錯誤"
// @Router       /auth/register [post]
func (app *application) registerUser(c *gin.Context) {
	var register registerRequest

	if err := c.ShouldBindJSON(&register); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. 密碼加密 (Hashing)
	// bcrypt.GenerateFromPassword 會將明文密碼轉為雜湊值
	// []byte(register.Password) 是將字串轉為位元組陣列，這是 Go 處理加密常用的轉型
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(register.Password), bcrypt.DefaultCost)
	if err != nil {
		// 加密過程發生不可預期的錯誤
		c.JSON(http.StatusInternalServerError, gin.H{"Error": "Something went wrong"})
		return
	}

	// 2. 將加密後的密碼存回 register 物件 (或是直接給 user 物件)
	register.Password = string(hashedPassword)

	// 3. 建立資料庫物件 (Model Entity)
	// 這裡將前端傳來的 Request 資料轉成資料庫要用的 User 結構
	user := database.User{
		Email:    register.Email,
		Password: register.Password,
		Name:     register.Name,
	}

	// 4. 呼叫 Model 層將資料存入資料庫
	// 注意：截圖中寫 insert (小寫)，但在 Go 中跨 package 調用必須是大寫開頭 Insert
	err = app.models.Users.Insert(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "無法建立帳號", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "註冊成功",
		"id":      user.Id,
	})
}

// loginRequest 定義了登入需要的欄位
type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// login 處理使用者登入
// @Summary      使用者登入
// @Description  驗證電子郵件與密碼，成功後發放 JWT Token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      loginRequest  true  "登入資料"
// @Success      200      {object}  map[string]interface{} "回傳 Token 與使用者資訊"
// @Failure      401      {object}  map[string]string      "帳號或密碼錯誤"
// @Router       /auth/login [post]
func (app *application) login(c *gin.Context) {
	var input loginRequest

	// 1. 解析 JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "請提供正確的電子郵件與密碼"})
		return
	}

	// 2. 根據 Email 去資料庫找 User
	user, err := app.models.Users.GetByEmail(input.Email)
	if err != nil {
		// 基於安全考慮，我們不直接說「找不到帳號」，而是說「登入失敗」
		c.JSON(http.StatusUnauthorized, gin.H{"error": "帳號或密碼錯誤"})
		return
	}

	// 3. 比對密碼
	// 注意：資料庫存的是雜湊值 (hashedPassword)，前端傳來的是明文 (input.Password)
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "帳號或密碼錯誤"})
		return
	}

	// 4. 登入成功，簽發通行證 (JWT)
	token, err := app.generateToken(user.Id)
	if err != nil {
		app.logger.Println("Token 簽發失敗:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "登入過程中發生技術問題"})
		return
	}

	// 5. 回傳成功訊息、Token 與使用者資料
	c.JSON(http.StatusOK, gin.H{
		"message": "登入成功",
		"token":   token,
		"user":    user,
	})
}
