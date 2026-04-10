package models

import "gorm.io/gorm"

type Review struct {
	gorm.Model
	Author    string `json:"author"`
	Comment   string `json:"comment"`
	Rating    int    `json:"rating"`
	ProductID uint   `json:"product_id"`

	Product Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}
