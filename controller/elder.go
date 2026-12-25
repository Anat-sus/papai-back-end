package controller

import (
	"errors"
	"net/http"
	"papai-back-end/controller/dto"
	"papai-back-end/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ElderController(router *gin.Engine) {
	// เส้นทางที่ผูกกับ Customer (ใช้ :id ชื่อเดียวกับ CustomerController เพื่อไม่ให้ Gin route ชนกัน)
	router.GET("/customers/:id/elders", getEldersByCustomer)
	router.POST("/customers/:id/elders", createElder)

	// เส้นทางจัดการผู้สูงอายุรายคน
	elderRoutes := router.Group("/elders")
	{
		elderRoutes.GET("/:id", getElderByID)
		elderRoutes.PUT("/:id", updateElder)
		elderRoutes.DELETE("/:id", deleteElder)
	}
}

// 1. GET /customers/:id/elders
func getEldersByCustomer(c *gin.Context) {
	customerID := c.Param("id")

	elderService := service.NewElderService()
	elders, err := elderService.GetByCustomerID(customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result := make([]dto.ElderInfo, 0, len(elders))
	for _, e := range elders {
		result = append(result, dto.ToElderInfo(e))
	}

	c.JSON(http.StatusOK, result)
}

// 2. POST /customers/:id/elders
func createElder(c *gin.Context) {
	customerID := c.Param("id")

	var req dto.ElderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	elderService := service.NewElderService()
	elder, err := elderService.Create(customerID, service.ElderInput{
		FirstName:         req.FirstName,
		LastName:          req.LastName,
		BirthDate:         req.BirthDate,
		CongenitalDisease: req.CongenitalDisease,
		SpecialNeeds:      req.SpecialNeeds,
		Address:           req.Address,
		Latitude:          req.Latitude,
		Longitude:         req.Longitude,
		EmergencyName:     req.EmergencyName,
		EmergencyTel:      req.EmergencyTel,
		ProfileImage:      req.ProfileImage,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToElderInfo(elder))
}

// 3. GET /elders/:id
func getElderByID(c *gin.Context) {
	elderID := c.Param("id")

	elderService := service.NewElderService()
	elder, err := elderService.GetByID(elderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "elder not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ToElderInfo(elder))
}

// 4. PUT /elders/:id
func updateElder(c *gin.Context) {
	elderID := c.Param("id")

	var req dto.ElderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	elderService := service.NewElderService()
	elder, err := elderService.Update(elderID, service.ElderInput{
		FirstName:         req.FirstName,
		LastName:          req.LastName,
		BirthDate:         req.BirthDate,
		CongenitalDisease: req.CongenitalDisease,
		SpecialNeeds:      req.SpecialNeeds,
		Address:           req.Address,
		Latitude:          req.Latitude,
		Longitude:         req.Longitude,
		EmergencyName:     req.EmergencyName,
		EmergencyTel:      req.EmergencyTel,
		ProfileImage:      req.ProfileImage,
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "elder not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ToElderInfo(elder))
}

// 5. DELETE /elders/:id
func deleteElder(c *gin.Context) {
	elderID := c.Param("id")

	elderService := service.NewElderService()
	err := elderService.Delete(elderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "elder not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "elder deleted"})
}
