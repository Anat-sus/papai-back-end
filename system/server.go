package system

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"papai-back-end/controller"

	"time"

	"github.com/gin-contrib/cors"
)

func StartServer() {
	// โหลด Environment Variables จากไฟล์ .env
	err := godotenv.Load()
	if err != nil {
		// panic("Error loading .env file")
		log.Print("Error loading .env file")
	}

	// ตั้งค่าโหมดการทำงานของ Gin (เช่น debug หรือ release)
	gin.SetMode(os.Getenv("GIN_MODE"))

	// เริ่มใช้งาน Gin Router
	router := gin.Default()
	// ปิดคำเตือนเรื่อง Trusted Proxies เพื่อความปลอดภัย
	router.SetTrustedProxies(nil)

	// ตั้งค่า CORS Middleware (ต้องวางก่อน Route ทั้งหมด!)
	router.Use(cors.New(cors.Config{
		// ช่วงพัฒนาเปิดรับทุก Origin ก่อน (ตอนขึ้น Production ค่อยระบุโดเมนหน้าบ้านจริง)
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false, // ถ้าใช้ "*" ต้องเป็น false (ถ้าจะเปิด true ให้ระบุโดเมนชัดๆ แทน "*")
		MaxAge:           12 * time.Hour,
	}))

	// สร้าง Route แบบง่ายๆ เอาไว้เทสระบบ
	router.GET("/ping", ping)
	controller.CustomerController(router)
	controller.ElderController(router)

	// ดึงพอร์ตที่ต้องการใช้งาน
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server is running on port %s", port)
	router.Run(":" + port)
}

func ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}
