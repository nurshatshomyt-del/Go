package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Name       string  `json:"name"`
	Price      float64 `json:"price"`
	Stock      int     `json:"stock"`
	CategoryID uint    `json:"category_id"`

	Category Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Orders   []Order  `json:"orders,omitempty"`
	Reviews  []Review `json:"reviews,omitempty"`
}
