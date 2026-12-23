package repository

import (
	"context"
	"papai-back-end/model/entity"
	"papai-back-end/model/query"
)

// 1. ตัวทำงานจริง (struct ตัวเล็ก = private)
type customerRepository struct{}

// 2. ใบเมนูสัญญา (interface ตัวใหญ่ = public ให้ service เรียกใช้)
type CustomerRepository interface {
	GetCustomerByLineID(lineID string) (*entity.Customer, error)
	GetCustomerByID(customerID string) (*entity.Customer, error)
	CreateCustomer(customer *entity.Customer) error
}

// 3. Constructor สำหรับสร้างตัวแทนของ Repository
func NewCustomerRepository() CustomerRepository {
	return &customerRepository{}
}

// 4. ค้นหา Customer จาก line_id (ใช้ตอน Login และเช็กซ้ำตอน Register)
func (r *customerRepository) GetCustomerByLineID(lineID string) (*entity.Customer, error) {
	ctx := context.Background()
	customerQuery := query.Customer.WithContext(ctx)

	// SQL: SELECT * FROM customers WHERE line_id = ? LIMIT 1
	customer, err := customerQuery.Where(query.Customer.LineID.Eq(lineID)).First()
	return customer, err
}

// 5. ค้นหา Customer จาก customer_id (ใช้ตอน Get Profile)
func (r *customerRepository) GetCustomerByID(customerID string) (*entity.Customer, error) {
	ctx := context.Background()
	customerQuery := query.Customer.WithContext(ctx)

	// SQL: SELECT * FROM customers WHERE customer_id = ? LIMIT 1
	customer, err := customerQuery.Where(query.Customer.CustomerID.Eq(customerID)).First()
	return customer, err
}

// 6. เพิ่ม Customer ใหม่ลงตาราง customers (ใช้ตอน Register)
func (r *customerRepository) CreateCustomer(customer *entity.Customer) error {
	ctx := context.Background()
	customerQuery := query.Customer.WithContext(ctx)

	// SQL: INSERT INTO customers (...) VALUES (...)
	err := customerQuery.Create(customer)
	return err
}
