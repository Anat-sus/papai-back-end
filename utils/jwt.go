package utils

// import (
// 	"fmt"
// 	"log"
// 	"net/http"
// 	"os"
// 	"strconv"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"github.com/golang-jwt/jwt/v5"
// 	"github.com/google/uuid"
// )

// // 1. สร้าง JWT Access Token โดยฝัง user_id และ role ไว้ข้างใน
// func GenerateToken(userID string, role string) (string, error) {
// 	jwtSecret := []byte(os.Getenv("JWT_SECRET"))

// 	jwtExpHrs, err := strconv.Atoi(os.Getenv("JWT_EXPIRATION_HOURS"))
// 	if err != nil || jwtExpHrs <= 0 {
// 		log.Println("Invalid JWT_EXPIRATION_HOURS, using default 24 hours")
// 		jwtExpHrs = 24
// 	}

// 	claims := jwt.MapClaims{
// 		"user_id": userID,
// 		"role":    role,
// 		"type":    "access",
// 		"jti":     uuid.NewString(),
// 		"exp":     time.Now().Add(time.Duration(jwtExpHrs) * time.Hour).Unix(),
// 	}

// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
// 	tokenString, err := token.SignedString(jwtSecret)
// 	if err != nil {
// 		return "", err
// 	}

// 	return tokenString, nil
// }

// // 2. ตรวจสอบลายเซ็นและวันหมดอายุของ Token
// func ValidateToken(tokenString string, secret []byte) (*jwt.Token, error) {
// 	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
// 		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
// 			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
// 		}
// 		return secret, nil
// 	})
// }

// // 3. Middleware ตรวจบัตรผ่าน (ยามหน้าประตู)
// func AuthMiddleware(public []string) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		// ถ้าเป็นเส้นทางสาธารณะ (ไม่ต้องตรวจบัตร) ให้ผ่านไปเลย
// 		for _, path := range public {
// 			if c.Request.URL.Path == path {
// 				c.Next()
// 				return
// 			}
// 		}

// 		// ดึงค่าจาก Header Authorization
// 		authHeader := c.GetHeader("Authorization")
// 		if authHeader == "" {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
// 			return
// 		}

// 		// แยก "Bearer " กับตัว Token ออกจากกัน
// 		parts := strings.Split(authHeader, " ")
// 		if len(parts) != 2 || parts[0] != "Bearer" {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
// 			return
// 		}
// 		tokenString := parts[1]

// 		// ตรวจ Token กับรหัสลับ JWT_SECRET
// 		jwtSecret := []byte(os.Getenv("JWT_SECRET"))
// 		token, err := ValidateToken(tokenString, jwtSecret)
// 		if err != nil || !token.Valid {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
// 			return
// 		}

// 		// แกะข้อมูล (Claims) และเช็กว่าเป็น Access Token
// 		claims, ok := token.Claims.(jwt.MapClaims)
// 		if !ok {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
// 			return
// 		}
// 		if typ, _ := claims["type"].(string); typ != "access" {
// 			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token type"})
// 			return
// 		}

// 		// แปะ user_id และ role ไว้บน Gin Context ให้ Controller ด่านถัดไปหยิบใช้
// 		c.Set("user_id", claims["user_id"])
// 		c.Set("role", claims["role"])

// 		c.Next()
// 	}
// }
