package model

type XrayTrafficReceipt struct {
	ID      int    `gorm:"primaryKey;autoIncrement:false"`
	BatchID string `gorm:"not null"`
}
