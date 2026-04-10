package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	CustomerName string `json:"customer_name"`
	Quantity     int    `json:"quantity"`
	ProductID    uint   `json:"product_id"`

	Product Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}
