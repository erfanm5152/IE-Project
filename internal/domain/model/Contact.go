package model

type Contact struct {
	ID          uint64 `json:"ID" gorm:"primarykey"`
	UserID      uint64 `json:"UserID" gorm:"not null;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:UserRefer" `
	ContactID   uint64 `json:"ContactID " gorm:"not null;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:UserRefer"`
	ContactName string `json:"ContactName" gorm:"not null"`
}
