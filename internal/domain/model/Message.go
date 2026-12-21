package model

import "time"

type Message struct {
	ID        uint64    `json:"ID" gorm:"primarykey"`
	ChatID    uint64    `json:"ChatID" gorm:"not null;foreignKey:ChatID; constraint:OnDelete:CASCADE" `
	Sender    uint64    `json:"Sender" gorm:"not null;foreignKey:UserID; constraint:OnDelete:CASCADE"`
	Receiver  uint64    `json:"Receiver" gorm:"not null;foreignKey:UserID; constraint:OnDelete:CASCADE"`
	Content   string    `json:"Content" gorm:"not null"`
	CreatedAt time.Time `gorm:"type:timestamp;not null;default:current_timestamp"`
}
