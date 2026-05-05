package models

import "time"

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"unique;not null" json:"username" binding:"required,min=3"`
	Password  string    `gorm:"not null" json:"password" binding:"required,min=6"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type Product struct {
	ID    uint    `gorm:"primaryKey" json:"id"`
	Name  string  `json:"name" binding:"required"`
	Price float64 `json:"price" binding:"required"`
}

type Outbox struct {
	ID        uint      `gorm:"primaryKey"`
	Topic     string    `gorm:"not null"`
	Payload   string    `gorm:"type:text"`
	Processed bool      `gorm:"default:false;index"`
	CreatedAt time.Time
}