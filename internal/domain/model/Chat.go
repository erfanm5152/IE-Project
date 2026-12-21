package model

import "time"

type Chat struct {
	ID        uint64    `json:"ID" gorm:"primarykey"`
	TempID    uint64    `json:"tempID" gorm:"autoIncrement"`
	User1     uint64    `json:"user1" gorm:"reference:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	User2     uint64    `json:"user2" gorm:"reference:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Messages  []Message `json:"messages" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;reference:ID"`
	CreatedAt time.Time `gorm:"type:timestamp;not null;default:current_timestamp"`
}
