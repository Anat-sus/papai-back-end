package dto

import (
	"papai-back-end/model/entity"
	"time"
)

// ขาเข้าสำหรับสร้างและแก้ไขโปรไฟล์ผู้สูงอายุ (POST /customers/:id/elders และ PUT /elders/:id)
type ElderRequest struct {
	FirstName         string  `json:"first_name" binding:"required"`
	LastName          string  `json:"last_name" binding:"required"`
	BirthDate         string  `json:"birth_date" binding:"required"` // รูปแบบ "YYYY-MM-DD" เช่น "1950-05-12"
	CongenitalDisease *string `json:"congenital_disease"`
	SpecialNeeds      *string `json:"special_needs"`
	Address           string  `json:"address"`
	Latitude          float64 `json:"latitude"`
	Longitude         float64 `json:"longitude"`
	EmergencyName     *string `json:"emergency_name"`
	EmergencyTel      *string `json:"emergency_tel"`
	ProfileImage      *string `json:"profile_image"`
}

// ขาออกสำหรับส่งกลับไปหน้าบ้าน
type ElderInfo struct {
	ElderID           string  `json:"elder_id"`
	CustomerID        string  `json:"customer_id"`
	FirstName         string  `json:"first_name"`
	LastName          string  `json:"last_name"`
	FullName          string  `json:"full_name"`
	BirthDate         string  `json:"birth_date"` // ส่งกลับเป็น "YYYY-MM-DD" เพื่อใส่ลง <input type="date"> ได้เลย
	Age               int     `json:"age"`        // คำนวณอายุให้อัตโนมัติจากวันเกิด
	CongenitalDisease *string `json:"congenital_disease"`
	SpecialNeeds      *string `json:"special_needs"`
	Address           string  `json:"address"`
	Latitude          float64 `json:"latitude"`
	Longitude         float64 `json:"longitude"`
	EmergencyName     *string `json:"emergency_name"`
	EmergencyTel      *string `json:"emergency_tel"`
	ProfileImage      *string `json:"profile_image"`
}

// แปลง entity.Elder จาก DB เป็น dto.ElderInfo สำหรับส่ง JSON
func ToElderInfo(e *entity.Elder) ElderInfo {
	return ElderInfo{
		ElderID:           e.ElderID,
		CustomerID:        e.CustomerID,
		FirstName:         e.FirstName,
		LastName:          e.LastName,
		FullName:          e.FirstName + " " + e.LastName,
		BirthDate:         e.BirthDate.Format("2006-01-02"),
		Age:               calculateAge(e.BirthDate),
		CongenitalDisease: e.CongenitalDisease,
		SpecialNeeds:      e.SpecialNeeds,
		Address:           e.Address,
		Latitude:          e.Latitude,
		Longitude:         e.Longitude,
		EmergencyName:     e.EmergencyName,
		EmergencyTel:      e.EmergencyTel,
		ProfileImage:      e.ProfileImage,
	}
}

// คำนวณอายุจากวันเกิดเทียบกับวันที่ปัจจุบัน
func calculateAge(birthDate time.Time) int {
	now := time.Now()
	age := now.Year() - birthDate.Year()
	if now.Month() < birthDate.Month() ||
		(now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}
