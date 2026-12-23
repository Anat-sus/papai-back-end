package dto

// ขาเข้าสำหรับ Register Customer (POST /auth/register/customer)
type CustomerRegisterRequest struct {
	LineID    string `json:"line_id" binding:"required"`
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Tel       string `json:"tel" binding:"required"`
}

// ขาเข้าสำหรับ LINE Login (POST /auth/line-login)
type LineLoginRequest struct {
	LineID string `json:"line_id" binding:"required"`
}

// ขาออกข้อมูลโปรไฟล์ของ Customer (ใช้ทั้งตอน Register, Login และ Get Profile)
type CustomerInfo struct {
	CustomerID string `json:"customer_id"`
	LineID     string `json:"line_id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	FullName   string `json:"full_name"`
	Tel        string `json:"tel"`
	IsActive   bool   `json:"is_active"`
	JwtToken   string `json:"jwt_token,omitempty"`
}

// เมธอดช่วยรวมชื่อ-นามสกุล (สไตล์เดียวกับชีทอาจารย์)
func (c *CustomerInfo) SetFullName(firstName, lastName string) {
	c.FullName = firstName + " " + lastName
}
