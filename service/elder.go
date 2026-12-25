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

type ElderInput struct {
	FirstName         string
	LastName          string
	BirthDate         string
	CongenitalDisease *string
	SpecialNeeds      *string
	Address           string
	Latitude          float64
	Longitude         float64
	EmergencyName     *string
	EmergencyTel      *string
	ProfileImage      *string
}

type elderService struct{}

type ElderService interface {
	GetByCustomerID(customerID string) ([]*entity.Elder, error)
	GetByID(elderID string) (*entity.Elder, error)
	Create(customerID string, input ElderInput) (*entity.Elder, error)
	Update(elderID string, input ElderInput) (*entity.Elder, error)
	Delete(elderID string) error
}

func NewElderService() ElderService {
	return &elderService{}
}

func (s *elderService) GetByCustomerID(customerID string) ([]*entity.Elder, error) {
	elderRepo := repository.NewElderRepository()
	return elderRepo.GetEldersByCustomerID(customerID)
}

func (s *elderService) GetByID(elderID string) (*entity.Elder, error) {
	elderRepo := repository.NewElderRepository()
	return elderRepo.GetElderByID(elderID)
}

func (s *elderService) Create(customerID string, input ElderInput) (*entity.Elder, error) {
	// 1. เช็กก่อนว่า customer_id นี้มีอยู่จริงในตาราง customers ไหม
	customerRepo := repository.NewCustomerRepository()
	_, err := customerRepo.GetCustomerByID(customerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("customer not found")
		}
		return nil, err
	}

	// 2. แปลง string "YYYY-MM-DD" เป็น time.Time
	birthDate, err := time.Parse("2006-01-02", input.BirthDate)
	if err != nil {
		return nil, fmt.Errorf("invalid birth_date format (use YYYY-MM-DD)")
	}

	// 3. สร้าง entity.Elder ใหม่พร้อมเจนรหัส ELD-...
	newElder := &entity.Elder{
		ElderID:           "ELD-" + uuid.NewString(),
		CustomerID:        customerID,
		FirstName:         input.FirstName,
		LastName:          input.LastName,
		BirthDate:         birthDate,
		CongenitalDisease: input.CongenitalDisease,
		SpecialNeeds:      input.SpecialNeeds,
		Address:           input.Address,
		Latitude:          input.Latitude,
		Longitude:         input.Longitude,
		EmergencyName:     input.EmergencyName,
		EmergencyTel:      input.EmergencyTel,
		ProfileImage:      input.ProfileImage,
	}

	elderRepo := repository.NewElderRepository()
	if err := elderRepo.CreateElder(newElder); err != nil {
		return nil, err
	}

	return newElder, nil
}

func (s *elderService) Update(elderID string, input ElderInput) (*entity.Elder, error) {
	elderRepo := repository.NewElderRepository()

	// 1. ดึงข้อมูลเดิมก่อน (ถ้าไม่มีจะคืน gorm.ErrRecordNotFound)
	existing, err := elderRepo.GetElderByID(elderID)
	if err != nil {
		return nil, err
	}

	// 2. แปลงวันเกิดใหม่
	birthDate, err := time.Parse("2006-01-02", input.BirthDate)
	if err != nil {
		return nil, fmt.Errorf("invalid birth_date format (use YYYY-MM-DD)")
	}

	// 3. อัปเดตค่าใหม่ทับลงใน struct เดิม (เก็บ ElderID และ CustomerID เดิมไว้)
	existing.FirstName = input.FirstName
	existing.LastName = input.LastName
	existing.BirthDate = birthDate
	existing.CongenitalDisease = input.CongenitalDisease
	existing.SpecialNeeds = input.SpecialNeeds
	existing.Address = input.Address
	existing.Latitude = input.Latitude
	existing.Longitude = input.Longitude
	existing.EmergencyName = input.EmergencyName
	existing.EmergencyTel = input.EmergencyTel
	existing.ProfileImage = input.ProfileImage

	if err := elderRepo.UpdateElder(existing); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *elderService) Delete(elderID string) error {
	elderRepo := repository.NewElderRepository()

	// เช็กว่ามีตัวตนก่อนลบ
	_, err := elderRepo.GetElderByID(elderID)
	if err != nil {
		return err
	}

	return elderRepo.DeleteElder(elderID)
}
