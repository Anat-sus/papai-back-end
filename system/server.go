package system

import (
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"papai-back-end/controller"
)

func StartServer() {
	// 1. โหลด .env (ถ้าไม่มีไฟล์ตอนรันบน Docker/Portainer จะใช้ค่าจาก Environment แทน)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using OS environment variables")
	}

	// ตั้งค่าโหมดการทำงานของ Gin (เช่น debug หรือ release)
	gin.SetMode(os.Getenv("GIN_MODE"))

	// เริ่มใช้งาน Gin Router
	router := gin.Default()
	// 2. เชื่อถือ Docker bridge networks ที่ Nginx Proxy Manager อยู่
	router.SetTrustedProxies([]string{"172.16.0.0/12"})

	// ตั้งค่า CORS Middleware (ต้องวางก่อน Route ทั้งหมด!)
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	// 3. เพิ่ม Route /health คู่กับ /ping
	router.GET("/ping", ping)
	router.GET("/health", health)
	controller.CustomerController(router)
	controller.ElderController(router)

	// ดึงพอร์ตที่ต้องการใช้งาน
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server is running on port %s", port)
	// 4. ฟังบน 0.0.0.0 เพื่อให้ Nginx Proxy Manager เชื่อมต่อผ่าน Docker network ได้
	router.Run("0.0.0.0:" + port)
}

func ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}

func health(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
	})
}
