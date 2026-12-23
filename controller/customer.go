package controller

import (
	"errors"
	"net/http"
	"papai-back-end/controller/dto"
	"papai-back-end/service"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"
)

func CustomerController(router *gin.Engine) {
	// เส้นทางสมัครสมาชิก & ล็อกอิน
	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/register/customer", registerCustomer)
		authRoutes.POST("/line-login", lineLogin)
	}

	// เส้นทางดูโปรไฟล์ (ช่วงยังไม่ใส่ JWT รับ id ผ่าน URL ไปก่อน)
	customerRoutes := router.Group("/customers")
	{
		customerRoutes.GET("/:id", getCustomerProfile)
	}
}

// 1. POST /auth/register/customer
func registerCustomer(c *gin.Context) {
	var req dto.CustomerRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	customerService := service.NewCustomerService()
	customer, err := customerService.Register(req.LineID, req.FirstName, req.LastName, req.Tel)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	customerInfo := dto.CustomerInfo{}
	copier.Copy(&customerInfo, customer)
	customerInfo.SetFullName(customer.FirstName, customer.LastName)

	c.JSON(http.StatusCreated, customerInfo)
}

// 2. POST /auth/line-login
func lineLogin(c *gin.Context) {
	var req dto.LineLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	customerService := service.NewCustomerService()
	customer, err := customerService.LineLogin(req.LineID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// ถ้ายังไม่เคยลงทะเบียนใน DB
	if customer == nil {
		c.JSON(http.StatusOK, gin.H{
			"is_registered": false,
			"line_id":       req.LineID,
		})
		return
	}

	// ถ้าเคยลงทะเบียนแล้ว แปลงเป็น DTO ส่งกลับ
	customerInfo := dto.CustomerInfo{}
	copier.Copy(&customerInfo, customer)
	customerInfo.SetFullName(customer.FirstName, customer.LastName)

	c.JSON(http.StatusOK, gin.H{
		"is_registered": true,
		"role":          "customer",
		"profile":       customerInfo,
	})
}

// 3. GET /customers/:id
func getCustomerProfile(c *gin.Context) {
	customerID := c.Param("id")

	customerService := service.NewCustomerService()
	customer, err := customerService.GetProfile(customerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "customer not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	customerInfo := dto.CustomerInfo{}
	copier.Copy(&customerInfo, customer)
	customerInfo.SetFullName(customer.FirstName, customer.LastName)

	c.JSON(http.StatusOK, customerInfo)
}
