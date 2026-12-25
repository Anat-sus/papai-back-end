package repository

import (
	"context"
	"papai-back-end/model/entity"
	"papai-back-end/model/query"
)

type elderRepository struct{}

type ElderRepository interface {
	GetEldersByCustomerID(customerID string) ([]*entity.Elder, error)
	GetElderByID(elderID string) (*entity.Elder, error)
	CreateElder(elder *entity.Elder) error
	UpdateElder(elder *entity.Elder) error
	DeleteElder(elderID string) error
}

func NewElderRepository() ElderRepository {
	return &elderRepository{}
}

// ดึงผู้สูงอายุทั้งหมดของ Customer คนนี้ (1 Customer มีได้หลายคน)
func (r *elderRepository) GetEldersByCustomerID(customerID string) ([]*entity.Elder, error) {
	ctx := context.Background()
	elderQuery := query.Elder.WithContext(ctx)

	return elderQuery.Where(query.Elder.CustomerID.Eq(customerID)).Find()
}

// ดึงผู้สูงอายุ 1 คนจาก elder_id
func (r *elderRepository) GetElderByID(elderID string) (*entity.Elder, error) {
	ctx := context.Background()
	elderQuery := query.Elder.WithContext(ctx)

	return elderQuery.Where(query.Elder.ElderID.Eq(elderID)).First()
}

// เพิ่มผู้สูงอายุใหม่ลงตาราง elders
func (r *elderRepository) CreateElder(elder *entity.Elder) error {
	ctx := context.Background()
	elderQuery := query.Elder.WithContext(ctx)

	return elderQuery.Create(elder)
}

// อัปเดตข้อมูลผู้สูงอายุทั้งแถว (Save จะอัปเดตตาม primary key elder_id)
func (r *elderRepository) UpdateElder(elder *entity.Elder) error {
	ctx := context.Background()
	elderQuery := query.Elder.WithContext(ctx)

	return elderQuery.Save(elder)
}

// ลบผู้สูงอายุตาม elder_id
func (r *elderRepository) DeleteElder(elderID string) error {
	ctx := context.Background()
	elderQuery := query.Elder.WithContext(ctx)

	_, err := elderQuery.Where(query.Elder.ElderID.Eq(elderID)).Delete(&entity.Elder{})
	return err
}
