package main

import (
	"papai-back-end/model/query"
	"papai-back-end/repository"
	"papai-back-end/system"
)

func main() {
	db, err := repository.NewDbConnection()
	if err != nil {
		panic("Error connecting to database")
	}

	// ส่ง connection DB ให้ตัวช่วย query ของ GORM Gen
	query.SetDefault(db)

	// เริ่มรันเซิร์ฟเวอร์ของเรากันเลย!
	system.StartServer()
}
