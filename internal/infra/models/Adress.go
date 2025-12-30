package models

type Address struct {
	AddressID int `gorm:"primaryKey"`
	UserID    int `gorm:"index"` // foreign key field
	Street    string
	City      string
	State     string
	ZipCode   string
	Country   string
}
