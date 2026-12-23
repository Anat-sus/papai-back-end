package service

import (
	"errors"
	"fmt"
	"papai-back-end/model/entity"
	"papai-back-end/repository"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 1. ตัวทำงานจริง (struct ตัวเล็ก = private)
type customerService struct{}

// 2. ใบเมนูสัญญา (interface ตัวใหญ่ = public ให้ controller เรียกใช้)
type CustomerService interface {
	Register(lineID, firstName, lastName, tel string) (*entity.Customer, error)
	LineLogin(lineID string) (*entity.Customer, error)
	GetProfile(customerID string) (*entity.Customer, error)
}

// 3. Constructor
func NewCustomerService() CustomerService {
	return &customerService{}
}

// 4. สมัครสมาชิก Customer ใหม่
func (s *customerService) Register(lineID, firstName, lastName, tel string) (*entity.Customer, error) {
	customerRepo := repository.NewCustomerRepository()

	// เช็กก่อนว่า line_id นี้เคยสมัครแล้วหรือยัง
	existing, err := customerRepo.GetCustomerByLineID(lineID)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("line_id already registered")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// สร้างข้อมูล Customer ใหม่ (customer_id เป็น string เลยเจนด้วย uuid)
	newCustomer := &entity.Customer{
		CustomerID: "CUS-" + uuid.NewString(),
		LineID:     lineID,
		FirstName:  firstName,
		LastName:   lastName,
		Tel:        tel,
		IsActive:   true,
		CreatedAt:  time.Now(),
	}

	// สั่ง Repository บันทึกลงฐานข้อมูล
	err = customerRepo.CreateCustomer(newCustomer)
	if err != nil {
		return nil, err
	}

	return newCustomer, nil
}

// 5. ล็อกอินด้วย LINE (เช็กว่าเคยสมัครแล้วหรือยัง)
func (s *customerService) LineLogin(lineID string) (*entity.Customer, error) {
	customerRepo := repository.NewCustomerRepository()

	customer, err := customerRepo.GetCustomerByLineID(lineID)
	if err != nil {
		// ถ้าแค่ "หาไม่เจอใน DB" คืน nil, nil เพื่อให้รู้ว่ายังไม่เคยสมัคร
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	// เช็กว่าบัญชียังเปิดใช้งานอยู่ไหม
	if !customer.IsActive {
		return nil, fmt.Errorf("account is inactive")
	}

	return customer, nil
}

// 6. ดึงข้อมูลโปรไฟล์จาก customer_id
func (s *customerService) GetProfile(customerID string) (*entity.Customer, error) {
	customerRepo := repository.NewCustomerRepository()
	return customerRepo.GetCustomerByID(customerID)
}
