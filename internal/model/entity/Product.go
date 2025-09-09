package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Product struct {
	Id          string `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string `gorm:"type:varchar" json:"name"`
	Price       int64  `gorm:"type:bigint" json:"price"`
	IsAvailable bool   `gorm:"type:boolean" json:"is_available"`
	CreatedAt   int64  `gorm:"type:bigint" json:"created_at"`
	CreatedBy   string `gorm:"type:varchar" json:"created_by"`
	UpdatedAt   int64  `gorm:"type:bigint" json:"updated_at"`
	UpdatedBy   string `gorm:"type:varchar" json:"updated_by"`
}

func (base *Product) BeforeCreate(tx *gorm.DB) error {
	uuid := uuid.New()
	ct := time.Now().UnixMilli()
	tx.Statement.SetColumn("Id", uuid)
	tx.Statement.SetColumn("CreatedAt", ct)
	tx.Statement.SetColumn("UpdatedAt", ct)
	return nil
}

func (base *Product) BeforeUpdate(tx *gorm.DB) error {
	ct := time.Now().UnixMilli()
	tx.Statement.SetColumn("UpdatedAt", ct)
	return nil
}
