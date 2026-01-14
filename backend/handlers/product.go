package handlers

import (
	"log"
	"net/http"
	"product-inventory/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// request structures for api calls
type VariantRequest struct {
	Name    string   `json:"name" binding:"required"`
	Options []string `json:"options" binding:"required"`
}

type SubVariantRequest struct {
	SKU string `json:"sku" binding:"required"`
}

type CreateProductRequest struct {
	ProductName  string              `json:"product_name" binding:"required"`
	ProductCode  string              `json:"product_code" binding:"required"`
	ProductImage string              `json:"product_image"`
	HSNCode      string              `json:"hsn_code"`
	Active       bool                `json:"active"`
	IsFavourite  bool                `json:"is_favourite"`
	Variants     []VariantRequest    `json:"variants"`
	SubVariants  []SubVariantRequest `json:"sub_variants"`
}

// create a new product with all its variants and sub variants
func CreateProduct(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateProductRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// start a database transaction
		tx := db.Begin()
		if tx.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "transaction failed"})
			return
		}

		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// create the base product first
		product := models.Product{
			ID:           uuid.New(),
			ProductCode:  req.ProductCode,
			ProductName:  req.ProductName,
			ProductImage: req.ProductImage,
			HSNCode:      req.HSNCode,
			Active:       req.Active,
			IsFavourite:  req.IsFavourite,
			UpdatedDate:  time.Now(),
		}

		if err := tx.Create(&product).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create product"})
			return
		}

		// generate the next product id number
		var maxID int64
		tx.Model(&models.Product{}).Select("COALESCE(MAX(product_id), 0)").Scan(&maxID)
		product.ProductID = maxID + 1
		tx.Model(&product).Update("product_id", product.ProductID)

		// create all variants and their options
		for _, varReq := range req.Variants {
			variant := models.Variant{
				ID:        uuid.New(),
				ProductID: product.ID,
				Name:      varReq.Name,
			}

			if err := tx.Create(&variant).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create variant"})
				return
			}

			// now create all options under this variant
			for _, optValue := range varReq.Options {
				option := models.VariantOption{
					ID:        uuid.New(),
					VariantID: variant.ID,
					Value:     optValue,
				}

				if err := tx.Create(&option).Error; err != nil {
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create option"})
					return
				}
			}
		}

		// finally create all the sub variants with their skus
		for _, subReq := range req.SubVariants {
			subVariant := models.SubVariant{
				ID:        uuid.New(),
				ProductID: product.ID,
				SKU:       subReq.SKU,
			}

			if err := tx.Create(&subVariant).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create sub-variant"})
				return
			}
		}

		// commit the transaction if everything worked
		if err := tx.Commit().Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit"})
			return
		}

		// fetch the complete product with all relationships loaded
		var createdProduct models.Product
		db.Preload("Variants.Options").Preload("SubVariants").First(&createdProduct, "id = ?", product.ID)

		log.Printf("Product created: %s", product.ProductCode)
		c.JSON(http.StatusCreated, gin.H{
			"message": "product created successfully",
			"data":    createdProduct,
		})
	}
}

// list all products with pagination support
func ListProducts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 100 {
			limit = 20
		}

		offset := (page - 1) * limit

		var total int64
		db.Model(&models.Product{}).Count(&total)

		var products []models.Product
		if err := db.Preload("Variants.Options").
			Preload("SubVariants").
			Limit(limit).
			Offset(offset).
			Find(&products).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch products"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"total":    total,
			"page":     page,
			"limit":    limit,
			"products": products,
		})
	}
}
