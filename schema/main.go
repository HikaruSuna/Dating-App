package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/smtp"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type User struct {
	ID        string    `db:"id" json:"id"`
	Email     string    `db:"email" json:"email"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// 💡 1. 6桁の安全なランダム数字を作る関数
func generateOTP() (string, error) {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func sendEmail(to string, code string) error {
	smtpHost := "localhost:1025" // Mailpitの送信ポート

	// メールの文面を作成
	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"Subject: ログイン認証コード\r\n"+
		"\r\n"+
		"あなたの認証コードは %s です。5分以内にご入力ください。\r\n", to, code))

	return smtp.SendMail(smtpHost, nil, "system@matching-app.local", []string{to}, msg)
}

func main() {

	dsn := "host=127.0.0.1 port=5432 user=user password=password dbname=matching_db sslmode=disable"
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalln("データベース接続失敗:", err)
	}
	defer db.Close()

	r := gin.Default()

	r.POST("/auth/send-otp", func(c *gin.Context) {
		var req struct {
			Email string `json:"email"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "無効なデータです"})
			return
		}

		code, _ := generateOTP()
		expiresAt := time.Now().Add(5 * time.Minute)

		// データベースに保存
		query := `
			INSERT INTO auth_otps (email, code, expires_at) 
			VALUES ($1, $2, $3) 
			ON CONFLICT (email) DO UPDATE 
			SET code = EXCLUDED.code, expires_at = EXCLUDED.expires_at, created_at = CURRENT_TIMESTAMP
		`
		_, err = db.Exec(query, req.Email, code, expiresAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DBエラー"})
			return
		}

		// メールを送信
		go sendEmail(req.Email, code)

		c.JSON(http.StatusOK, gin.H{"message": "認証コードを送信しました"})
	})

	r.POST("/auth/verify-otp", func(c *gin.Context) {
		var req struct {
			Email string `json:"email"`
			Code  string `json:"code"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "無効なデータです"})
			return
		}

		// DBからコードと有効期限を取得
		var savedCode string
		var expiresAt time.Time
		err := db.QueryRow("SELECT code, expires_at FROM auth_otps WHERE email = $1", req.Email).Scan(&savedCode, &expiresAt)
		if err != nil || savedCode != req.Code || time.Now().After(expiresAt) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "コードが間違っているか、有効期限が切れています"})
			return
		}

		var user User
		userQuery := `
			INSERT INTO users (email) VALUES ($1) 
			ON CONFLICT (email) DO UPDATE SET updated_at = CURRENT_TIMESTAMP
			RETURNING id, email, created_at, updated_at
		`
		db.QueryRowx(userQuery, req.Email).StructScan(&user)

		db.Exec("DELETE FROM auth_otps WHERE email = $1", req.Email)

		c.JSON(http.StatusOK, gin.H{
			"message": "ログイン成功！",
			"user":    user,
		})
	})

	fmt.Println("サーバーを起動します...")
	r.Run(":8080")
}
