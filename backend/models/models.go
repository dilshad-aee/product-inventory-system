package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// product model, this is the base product information
type Product struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID    int64           `gorm:"unique" json:"product_id"`
	ProductCode  string          `gorm:"unique" json:"product_code"`
	ProductName  string          `json:"product_name"`
	ProductImage string          `json:"product_image"`
	CreatedDate  time.Time       `gorm:"autoCreateTime" json:"created_date"`
	UpdatedDate  time.Time       `json:"updated_date"`
	CreatedUser  uuid.UUID       `gorm:"type:uuid" json:"created_user"`
	IsFavourite  bool            `json:"is_favourite"`
	Active       bool            `json:"active"`
	HSNCode      string          `json:"hsn_code"`
	TotalStock   decimal.Decimal `gorm:"type:numeric(20,8);default:0" json:"total_stock"`
	
	// relationships to other tables
	Variants    []Variant    `gorm:"foreignKey:ProductID;references:ID" json:"variants,omitempty"`
	SubVariants []SubVariant `gorm:"foreignKey:ProductID;references:ID" json:"sub_variants,omitempty"`
}

// variant represents different types like size, color, flavor etc
type Variant struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID uuid.UUID `gorm:"type:uuid" json:"product_id"`
	Name      string    `json:"name"`
	
	// Relationships
	// options under this variant
	Options []VariantOption `gorm:"foreignKey:VariantID;references:ID" json:"options,omitempty"`
}

// variant option is the actual value, like red or small
type VariantOption struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	VariantID uuid.UUID `gorm:"type:uuid" json:"variant_id"`
	Value     string    `json:"value"`
}

// sub variant is the actual sellable item, like a specific sku
type SubVariant struct {
	ID        uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID uuid.UUID       `gorm:"type:uuid" json:"product_id"`
	SKU       string          `json:"sku"`
	Stock     decimal.Decimal `gorm:"type:numeric(20,8);default:0" json:"stock"`
}

// stock transaction records all stock movements, both in and out
type StockTransaction struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID       uuid.UUID       `gorm:"type:uuid" json:"product_id"`
	SubVariantID    uuid.UUID       `gorm:"type:uuid" json:"sub_variant_id"`
	Quantity        decimal.Decimal `gorm:"type:numeric(20,8)" json:"quantity"`
	TransactionType string          `json:"transaction_type"` // "STOCK_IN" or "STOCK_OUT"
	TransactionDate time.Time       `json:"transaction_date"`
}
