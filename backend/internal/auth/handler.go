package auth

import (
	"assignment/taskflow/internal/utils"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}
	log.Println("req", req)
	fields := map[string]string{}

	if req.Name == "" {
		fields["name"] = "is required"
	}
	if req.Email == "" {
		fields["email"] = "is required"
	}
	if req.Password == "" {
		fields["password"] = "is required"
	}

	if len(fields) > 0 {
		utils.ValidationError(c, fields)
		return
	}

	hashed, _ := HashPassword(req.Password)
	_, err := h.db.Exec("INSERT INTO users (name, email, password) VALUES ($1, $2, $3)", req.Name, req.Email, hashed)
	if err != nil {
		c.JSON(500, gin.H{"error": "User already exists"})
		return
	}

	c.JSON(200, gin.H{"message": "User registered successfully"})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	var id uuid.UUID
	var email, storedHash string
	err := h.db.QueryRow("SELECT id, email, password FROM users WHERE email = $1", req.Email).Scan(&id, &email, &storedHash)
	if err != nil {
		c.JSON(401, gin.H{"error": "Invalid email or password"})
		return
	}

	if !CheckPasswordHash(req.Password, storedHash) {
		c.JSON(401, gin.H{"error": "Invalid email or password"})
		return
	}

	token, err := GenerateToken(id, email)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to generate token"})
		return
	}

	c.SetCookie("token", token, 3600*24, "/", "", false, true,)

	c.JSON(200, gin.H{"message": "Login successful"})
}
