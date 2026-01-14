package handlers

import (
	"fmt"
	"log"
	"net/http"
	"product-inventory/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// constants for stock transaction types
const (
	StockIn  = "STOCK_IN"
	StockOut = "STOCK_OUT"
)

// request structure for adding or removing stock
type StockRequest struct {
	SubVariantID uuid.UUID `json:"sub_variant_id" binding:"required"`
	Quantity     string    `json:"quantity" binding:"required"`
}

// this helper calculates and updates the total stock for a product
func updateProductTotalStock(tx *gorm.DB, productID uuid.UUID) error {
	var total decimal.Decimal
	if err := tx.Model(&models.SubVariant{}).
		Select("COALESCE(SUM(stock), 0)").
		Where("product_id = ?", productID).
		Scan(&total).Error; err != nil {
		return err
	}

	return tx.Model(&models.Product{}).
		Where("id = ?", productID).
		Update("total_stock", total).Error
}

// common logic for both add and remove stock operations
func performStockOperation(
	c *gin.Context,
	db *gorm.DB,
	req StockRequest,
	qty decimal.Decimal,
	transactionType string,
	updateStockFunc func(decimal.Decimal, decimal.Decimal) decimal.Decimal,
) {
	// start a database transaction with row locking
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// fetch and lock the sub variant row to prevent race conditions
	var subVariant models.SubVariant
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&subVariant, "id = ?", req.SubVariantID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "sub-variant not found"})
		return
	}

	// make sure we have enough stock before removing
	if transactionType == StockOut && subVariant.Stock.LessThan(qty) {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient stock"})
		return
	}

	// create a record of this stock movement
	stockTxn := models.StockTransaction{
		ID:              uuid.New(),
		ProductID:       subVariant.ProductID,
		SubVariantID:    req.SubVariantID,
		Quantity:        qty,
		TransactionType: transactionType,
		TransactionDate: time.Now(),
	}

	if err := tx.Create(&stockTxn).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create transaction"})
		return
	}

	// update the stock quantity for this sub variant
	newStock := updateStockFunc(subVariant.Stock, qty)
	if err := tx.Model(&subVariant).Update("stock", newStock).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update stock"})
		return
	}

	// recalculate the total stock for the parent product
	if err := updateProductTotalStock(tx, subVariant.ProductID); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update total"})
		return
	}

	// save all changes if everything succeeded
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit"})
		return
	}

	// log what happened and send response
	action := "added"
	symbol := "+"
	if transactionType == StockOut {
		action = "removed"
		symbol = "-"
	}

	log.Printf("Stock %s: %s %s%s", action, req.SubVariantID, symbol, qty)
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("stock %s successfully", action)})
}

// add stock to a specific sub variant by sku
func AddStock(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req StockRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		qty, err := decimal.NewFromString(req.Quantity)
		if err != nil || qty.LessThanOrEqual(decimal.Zero) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid quantity"})
			return
		}

		performStockOperation(c, db, req, qty, StockIn,
			func(current, qty decimal.Decimal) decimal.Decimal {
				return current.Add(qty)
			})
	}
}

// remove stock from a specific sub variant by sku
func RemoveStock(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req StockRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		qty, err := decimal.NewFromString(req.Quantity)
		if err != nil || qty.LessThanOrEqual(decimal.Zero) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid quantity"})
			return
		}

		performStockOperation(c, db, req, qty, StockOut,
			func(current, qty decimal.Decimal) decimal.Decimal {
				return current.Sub(qty)
			})
	}
}

// generate a stock report for a given date range
func GetStockReport(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		from := c.Query("from")
		to := c.Query("to")

		// Parse dates
		startDate, _ := time.Parse("2006-01-02", from)
		endDate, _ := time.Parse("2006-01-02", to)

		if endDate.IsZero() {
			endDate = time.Now()
		}

		type ReportItem struct {
			ProductID    uuid.UUID       `json:"product_id"`
			ProductName  string          `json:"product_name"`
			SubVariantID uuid.UUID       `json:"sub_variant_id"`
			SKU          string          `json:"sku"`
			StockIn      decimal.Decimal `json:"stock_in"`
			StockOut     decimal.Decimal `json:"stock_out"`
			NetChange    decimal.Decimal `json:"net_change"`
		}

		var report []ReportItem

		query := `
			SELECT 
				p.id as product_id,
				p.product_name,
				sv.id as sub_variant_id,
				sv.sku,
				COALESCE(SUM(CASE WHEN st.transaction_type = $1 THEN st.quantity ELSE 0 END), 0) as stock_in,
				COALESCE(SUM(CASE WHEN st.transaction_type = $2 THEN st.quantity ELSE 0 END), 0) as stock_out,
				COALESCE(SUM(CASE WHEN st.transaction_type = $1 THEN st.quantity ELSE -st.quantity END), 0) as net_change
			FROM stock_transactions st
			JOIN products p ON st.product_id = p.id
			JOIN sub_variants sv ON st.sub_variant_id = sv.id
			WHERE st.transaction_date >= $3 AND st.transaction_date <= $4
			GROUP BY p.id, p.product_name, sv.id, sv.sku
			ORDER BY p.product_name, sv.sku
		`

		if err := db.Raw(query, StockIn, StockOut, startDate, endDate).Scan(&report).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate report"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"from":   from,
			"to":     to,
			"report": report,
		})
	}
}
