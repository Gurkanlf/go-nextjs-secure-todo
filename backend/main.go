package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB
var jwtSecret = []byte("YOUR_SUPER_SECRET_KEY")

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

type Todo struct {
	Id          int    `json:"id"`
	UserId      int    `json:"user_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IsCompleted bool   `json:"is_completed"`
	CreatedAt   string `json:"created_at"`
}

type RegisterInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func main() {
	var err error

	db, err = sql.Open("postgres", "host=localhost port=5432 user=postgres password=YOUR_DB_PASSWORD dbname=todo_app sslmode=disable")
	if err != nil {
		log.Fatalf("Veritabanı bağlantı hatası: %v", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatalf("Veritabanına ulaşılamadı: %v", err)
	}
	fmt.Println("PostgreSQL veritabanına başarıyla bağlandık!")

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.POST("/register", registerUser)
	r.POST("/login", loginUser)

	protected := r.Group("/")
	protected.Use(authMiddleware())
	{
		protected.POST("/todos", createTodo)
		protected.GET("/todos", getTodos)
		protected.PUT("/todos/:id", updateTodo)
		protected.DELETE("/todos/:id", deleteTodo)
	}

	r.Run(":8080")
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Giriş yapmanız gerekiyor! (Token bulunamadı)"})
			return
		}

		if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Geçersiz token formatı!"})
			return
		}
		tokenString := authHeader[7:]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("beklenmeyen imza metodu")
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Geçersiz veya süresi dolmuş token!"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token bilgileri okunamadı"})
			return
		}

		userID := int(claims["user_id"].(float64))
		c.Set("userID", userID)

		c.Next()
	}
}

func registerUser(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kullanıcı adı ve şifre zorunludur!"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Şifre güvenli hale getirilirken hata oluştu"})
		return
	}

	query := `INSERT INTO users (username, password_hash) VALUES ($1, $2)`
	_, err = db.Exec(query, input.Username, string(hashedPassword))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bu kullanıcı adı zaten alınmış!"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Kullanıcı kaydı başarıyla oluşturuldu!"})
}

func loginUser(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kullanıcı adı ve şifre zorunludur!"})
		return
	}

	var id int
	var passwordHash string
	query := `SELECT id, password_hash FROM users WHERE username = $1`
	err := db.QueryRow(query, input.Username).Scan(&id, &passwordHash)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Geçersiz kullanıcı adı veya şifre!"})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Geçersiz kullanıcı adı veya şifre!"})
		return
	}

	token, err := generateJWT(id, input.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Token oluşturulamadı"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Giriş başarılı!", "token": token})
}

func generateJWT(userID int, username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})
	return token.SignedString(jwtSecret)
}

func createTodo(c *gin.Context) {
	userID, _ := c.Get("userID")

	var newTodo Todo
	if err := c.ShouldBindJSON(&newTodo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz veri formatı!"})
		return
	}

	query := `INSERT INTO todos (title, description, user_id) VALUES ($1, $2, $3) RETURNING id, is_completed, created_at`
	err := db.QueryRow(query, newTodo.Title, newTodo.Description, userID.(int)).Scan(&newTodo.Id, &newTodo.IsCompleted, &newTodo.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Veri kaydedilirken hata oluştu: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, newTodo)
}

func getTodos(c *gin.Context) {

	userID, _ := c.Get("userID")

	query := `SELECT id, title, description, is_completed, created_at::text FROM todos WHERE user_id = $1 ORDER BY id DESC`
	rows, err := db.Query(query, userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Veriler çekilirken hata oluştu: " + err.Error()})
		return
	}
	defer rows.Close()

	todos := []Todo{}
	for rows.Next() {
		var t Todo
		err := rows.Scan(&t.Id, &t.Title, &t.Description, &t.IsCompleted, &t.CreatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Veri taranırken hata oluştu: " + err.Error()})
			return
		}
		todos = append(todos, t)
	}
	c.JSON(http.StatusOK, todos)
}

func updateTodo(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	var updatedTodo Todo
	if err := c.ShouldBindJSON(&updatedTodo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz veri formatı!"})
		return
	}

	query := `UPDATE todos SET title = $1, description = $2, is_completed = $3 WHERE id = $4 AND user_id = $5`
	result, err := db.Exec(query, updatedTodo.Title, updatedTodo.Description, updatedTodo.IsCompleted, id, userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Güncelleme hatası: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Görev bulunamadı veya bu işlem için yetkiniz yok!"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Görev başarıyla güncellendi"})
}

func deleteTodo(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	query := `DELETE FROM todos WHERE id = $1 AND user_id = $2`
	result, err := db.Exec(query, id, userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Silme hatası: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Görev bulunamadı veya bu işlem için yetkiniz yok!"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Görev başarıyla silindi"})
}
