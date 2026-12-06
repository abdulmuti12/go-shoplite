package gormrepo

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

type Checkouts struct{ DB *gorm.DB }

var checkoutLogger = logger.New(log.Default(), logger.Config{
	SlowThreshold: 200 * time.Millisecond, LogLevel: logger.Warn,
	IgnoreRecordNotFoundError: true, ParameterizedQueries: true,
})

type checkoutRecord struct {
	CustomerID    uint64
	RequestID     string
	RequestHash   string
	TransactionID uint64
	ReceiptJSON   string `gorm:"column:receipt_json"`
}

func (Checkouts) lookup(db *gorm.DB, customerID uint64, requestID string) (checkoutRecord, error) {
	var record checkoutRecord
	err := db.Table("customer_checkouts").Where("customer_id = ? AND request_id = ?", customerID, requestID).Take(&record).Error
	return record, err
}

func (r Checkouts) Receipt(ctx context.Context, customerID uint64, requestID string) (receipt checkout.Receipt, err error) {
	record, err := r.lookup(r.DB.WithContext(ctx), customerID, requestID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return receipt, checkout.ErrReceipt
	}
	if err != nil {
		return receipt, err
	}
	err = json.Unmarshal([]byte(record.ReceiptJSON), &receipt)
	return receipt, err
}

func (r Checkouts) Place(ctx context.Context, customerID uint64, in checkout.Input) (checkout.Receipt, bool, error) {
	var receipt checkout.Receipt
	var created bool
	if err := in.Validate(); err != nil {
		return receipt, false, err
	}
	payload, err := json.Marshal(in)
	if err != nil {
		return receipt, false, err
	}
	digest := sha256.Sum256(payload)
	hash := hex.EncodeToString(digest[:])
	err = r.DB.WithContext(ctx).Session(&gorm.Session{Logger: checkoutLogger}).Transaction(func(tx *gorm.DB) error {
		// Serialize checkout for this customer before reading the replay record.
		lock := clause.Locking{Strength: "UPDATE"}
		var customer struct{ Status string }
		err := tx.Table("customers").Clauses(lock).Select("status").Where("id = ?", customerID).Take(&customer).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return checkout.ErrAccount
		}
		if err != nil {
			return err
		}
		record, err := r.lookup(tx, customerID, in.RequestID)
		if err == nil {
			if record.RequestHash != hash {
				return checkout.ErrRequest
			}
			return json.Unmarshal([]byte(record.ReceiptJSON), &receipt)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if !strings.EqualFold(strings.TrimSpace(customer.Status), "active") {
			return checkout.ErrAccount
		}
		var product struct {
			Name, Status string
			Stock        int32
			Price        int64
		}
		err = tx.Table("product").Clauses(lock).Select("name", "status", "stock", "price").Where("id = ?", in.ProductID).Take(&product).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return checkout.ErrProduct
		}
		if err != nil {
			return err
		}
		if !strings.EqualFold(strings.TrimSpace(product.Status), "active") || product.Price <= 0 {
			return checkout.ErrProduct
		}
		if product.Price != in.ExpectedPrice {
			return checkout.ErrPrice
		}
		if product.Stock < in.Quantity {
			return checkout.ErrStock
		}

		addressID, shipping, err := checkoutAddress(tx, customerID, in)
		if err != nil {
			return err
		}
		var random [16]byte
		if _, err := rand.Read(random[:]); err != nil {
			return err
		}
		code := hex.EncodeToString(random[:])
		receipt = checkout.Receipt{
			RequestID: in.RequestID, OrderCode: "ORD-" + code, ProductName: product.Name, Status: "pending",
			Quantity: in.Quantity, UnitPrice: product.Price, Subtotal: product.Price * int64(in.Quantity), ShippingAddress: shipping,
		}
		order := struct {
			ID, IDProduct, CustomerID uint64
			OrderCode, Status         string
			Qty                       int32
			CreatedAt, UpdatedAt      time.Time
		}{IDProduct: in.ProductID, CustomerID: customerID, OrderCode: receipt.OrderCode, Status: receipt.Status, Qty: in.Quantity}
		if err := tx.Table("order").Create(&order).Error; err != nil {
			return err
		}
		payment := struct {
			ID, OrderID, AddressID  uint64
			TotalPayment            int64
			TransactionCode, Status string
			CreatedAt, UpdatedAt    time.Time
		}{OrderID: order.ID, AddressID: addressID, TotalPayment: receipt.Subtotal, TransactionCode: "TRX-" + code, Status: receipt.Status}
		if err := tx.Table("transaction").Create(&payment).Error; err != nil {
			return err
		}
		update := tx.Table("product").Where("id = ? AND stock >= ?", in.ProductID, in.Quantity).
			Updates(map[string]any{"stock": gorm.Expr("stock - ?", in.Quantity), "updated_at": time.Now()})
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return checkout.ErrStock
		}
		snapshot, err := json.Marshal(receipt)
		if err != nil {
			return err
		}
		record = checkoutRecord{CustomerID: customerID, RequestID: in.RequestID, RequestHash: hash, TransactionID: payment.ID, ReceiptJSON: string(snapshot)}
		if err := tx.Table("customer_checkouts").Create(&record).Error; err != nil {
			return err
		}
		created = true
		return nil
	})
	return receipt, created, err
}

func checkoutAddress(tx *gorm.DB, customerID uint64, in checkout.Input) (uint64, checkout.Address, error) {
	if in.ShippingAddress != nil {
		address := struct {
			ID, UserID uint64
			checkout.Address
			CreatedAt, UpdatedAt time.Time
		}{UserID: customerID, Address: *in.ShippingAddress}
		err := tx.Table("addresses").Create(&address).Error
		return address.ID, address.Address, err
	}
	var shipping checkout.Address
	err := tx.Table("addresses").Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("recipient_name, phone, address_line, COALESCE(NULLIF(city_name, ''), city) AS city, COALESCE(NULLIF(province_name, ''), province) AS province, postal_code").
		Where("id = ? AND user_id = ?", in.AddressID, customerID).Take(&shipping).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, shipping, checkout.ErrAddress
	}
	return in.AddressID, shipping, err
}
