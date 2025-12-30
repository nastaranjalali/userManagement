package models

type User struct {
	UserID      int    `gorm:"primaryKey"`
	Username    string `gorm:"not null;unique"`
	Email       string
	PhoneNumber string `gorm:"size:20"`

	// Relations
	Addresses []Address `gorm:"foreignKey:UserID;references:UserID"`
}
