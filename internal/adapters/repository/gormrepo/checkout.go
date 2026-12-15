package gormrepo

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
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

func receiptFromRecord(db *gorm.DB, record checkoutRecord) (receipt checkout.Receipt, err error) {
	if err = json.Unmarshal([]byte(record.ReceiptJSON), &receipt); err != nil {
		return receipt, err
	}
	// The receipt JSON is an immutable checkout snapshot. Payment state is
	// mutable, so always refresh it from the transaction owned by this receipt.
	var payment struct {
		PaymentStatus, Status, TransactionCode string
		checkout.Fulfillment
	}
	if err = db.Table("checkout_payments").Select("payment_status", "status", "transaction_code", "can_cancel", "payment_due_at", "tracking_number", "tracking_courier", "shipped_at", "delivered_at", "refunded_at").Where("id = ?", record.TransactionID).Take(&payment).Error; err != nil {
		return receipt, err
	}
	receipt.PaymentStatus = payment.PaymentStatus
	receipt.Status = payment.Status
	receipt.TransactionCode = payment.TransactionCode
	receipt.Fulfillment = payment.Fulfillment
	return receipt, nil
}

func (r Checkouts) Receipt(ctx context.Context, customerID uint64, requestID string) (receipt checkout.Receipt, err error) {
	db := r.DB.WithContext(ctx)
	record, err := r.lookup(db, customerID, requestID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return receipt, checkout.ErrReceipt
	}
	if err != nil {
		return receipt, err
	}
	return receiptFromRecord(db, record)
}

func (r Checkouts) History(ctx context.Context, customerID uint64, page int) (checkout.OrderHistory, error) {
	var rows []struct {
		RequestID, ReceiptJSON, TransactionCode, Status, PaymentStatus string
		ShippingCost, TotalPayment                                     int64
		checkout.Fulfillment
	}
	const pageSize = checkout.HistoryPageSize
	err := r.DB.WithContext(ctx).Table("customer_checkouts AS c").
		Select("c.request_id, c.receipt_json, payment.transaction_code, payment.status, payment.payment_status, payment.shipping_cost, payment.total_payment, payment.can_cancel, payment.payment_due_at, payment.tracking_number, payment.tracking_courier, payment.shipped_at, payment.delivered_at, payment.refunded_at").
		Joins("JOIN checkout_payments AS payment ON payment.id = c.transaction_id").
		Where("c.customer_id = ?", customerID).
		Order("c.transaction_id DESC").Offset((page - 1) * pageSize).Limit(pageSize + 1).Scan(&rows).Error
	if err != nil {
		return checkout.OrderHistory{}, err
	}
	result := checkout.OrderHistory{Page: page, HasMore: len(rows) > pageSize}
	if result.HasMore {
		rows = rows[:pageSize]
	}
	result.Orders = make([]checkout.OrderSummary, 0, len(rows))
	for _, row := range rows {
		var order checkout.OrderSummary
		if err := json.Unmarshal([]byte(row.ReceiptJSON), &order); err != nil {
			return checkout.OrderHistory{}, err
		}
		order.RequestID = row.RequestID
		order.TransactionCode = row.TransactionCode
		order.Status = row.Status
		order.PaymentStatus = row.PaymentStatus
		order.ShippingCost = row.ShippingCost
		order.TotalPayment = row.TotalPayment
		order.Fulfillment = row.Fulfillment
		result.Orders = append(result.Orders, order)
	}
	return result, nil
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
			receipt, err = receiptFromRecord(tx, record)
			return err
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if !strings.EqualFold(strings.TrimSpace(customer.Status), "active") {
			return checkout.ErrAccount
		}
		items := in.LineItems()
		lines := make([]checkout.ReceiptItem, 0, len(items))
		for _, item := range items {
			line, err := checkoutProduct(tx, lock, item)
			if err != nil {
				return err
			}
			lines = append(lines, line)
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
			TransactionCode: "TRX-" + code, RequestID: in.RequestID, OrderCode: "ORD-" + code, ProductName: lines[0].ProductName, Status: "pending",
			PaymentStatus: checkout.PaymentWaiting, ShippingCost: in.ShippingCost,
			ShippingCourier: in.ShippingCourier, ShippingService: in.ShippingService,
			ShippingName: in.ShippingName, ShippingETD: in.ShippingETD,
			UnitPrice: lines[0].UnitPrice, ShippingAddress: shipping,
		}
		if len(lines) > 1 {
			receipt.ProductName = fmt.Sprintf("%s dan %d produk lainnya", lines[0].ProductName, len(lines)-1)
			receipt.UnitPrice = 0
		}
		orderIDs := make([]uint64, 0, len(lines))
		for i := range lines {
			line := &lines[i]
			lineCode := code
			if i > 0 {
				lineCode = fmt.Sprintf("%s-%d", code, i+1)
			}
			line.OrderCode = "ORD-" + lineCode
			orderID, err := saveCheckoutLine(tx, customerID, *line, receipt.Status)
			if err != nil {
				return err
			}
			orderIDs = append(orderIDs, orderID)
			receipt.Quantity += line.Quantity
			receipt.Subtotal += line.Subtotal
		}
		due := time.Now().UTC().Add(checkout.PaymentWindow).Truncate(time.Millisecond)
		payment := struct {
			ID, OrderID, AddressID                 uint64
			TotalPayment                           int64
			TransactionCode, Status, PaymentStatus string
			ShippingCost                           int64
			ShippingCourier, ShippingService       string
			ShippingServiceName, ShippingETD       string
			PaymentDueAt                           time.Time
			CreatedAt, UpdatedAt                   time.Time
		}{OrderID: orderIDs[0], AddressID: addressID, TotalPayment: receipt.Subtotal + receipt.ShippingCost,
			ShippingCost: receipt.ShippingCost, ShippingCourier: receipt.ShippingCourier,
			ShippingService: receipt.ShippingService, ShippingServiceName: receipt.ShippingName, ShippingETD: receipt.ShippingETD,
			TransactionCode: receipt.TransactionCode, Status: receipt.Status, PaymentStatus: receipt.PaymentStatus, PaymentDueAt: due}
		if err := tx.Table("transaction").Create(&payment).Error; err != nil {
			return err
		}
		links := make([]map[string]any, 0, len(orderIDs))
		for _, id := range orderIDs {
			links = append(links, map[string]any{"order_id": id, "transaction_id": payment.ID})
		}
		if err := tx.Table("checkout_transaction_orders").Create(&links).Error; err != nil {
			return err
		}
		if in.Items != nil {
			receipt.Items = lines
		}
		receipt.TotalPayment = receipt.Subtotal + receipt.ShippingCost
		receipt.Fulfillment = checkout.Fulfillment{CanCancel: true, PaymentDueAt: &due}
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

func checkoutProduct(tx *gorm.DB, lock clause.Locking, item checkout.Item) (checkout.ReceiptItem, error) {
	var product struct {
		Name, Status    string
		Stock           int32
		Price           int64
		DiscountPercent string
	}
	err := tx.Table("product").Clauses(lock).Select("name", "status", "stock", "price", "discount_percent").Where("id = ?", item.ProductID).Take(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return checkout.ReceiptItem{}, checkout.ErrProduct
	}
	if err != nil {
		return checkout.ReceiptItem{}, err
	}
	if !strings.EqualFold(strings.TrimSpace(product.Status), "active") || product.Price <= 0 || product.Price > entity.MaxRupiah {
		return checkout.ReceiptItem{}, checkout.ErrProduct
	}
	discount, err := entity.ParseDiscount(product.DiscountPercent)
	if err != nil {
		return checkout.ReceiptItem{}, err
	}
	price := discount.SalePrice(product.Price)
	if price != item.ExpectedPrice {
		return checkout.ReceiptItem{}, checkout.ErrPrice
	}
	if product.Stock < item.Quantity {
		return checkout.ReceiptItem{}, checkout.ErrStock
	}
	return checkout.ReceiptItem{
		ProductID: item.ProductID, ProductName: product.Name, UnitPrice: price, BasePrice: product.Price, DiscountPercent: discount.Percent(),
		Quantity: item.Quantity, Subtotal: price * int64(item.Quantity),
	}, nil
}

func saveCheckoutLine(tx *gorm.DB, customerID uint64, line checkout.ReceiptItem, status string) (uint64, error) {
	order := struct {
		ID, IDProduct, CustomerID uint64
		OrderCode, Status         string
		Qty                       int32
		CreatedAt, UpdatedAt      time.Time
	}{IDProduct: line.ProductID, CustomerID: customerID, OrderCode: line.OrderCode, Status: status, Qty: line.Quantity}
	if err := tx.Table("order").Create(&order).Error; err != nil {
		return 0, err
	}
	update := tx.Table("product").Where("id = ? AND stock >= ?", line.ProductID, line.Quantity).
		Updates(map[string]any{"stock": gorm.Expr("stock - ?", line.Quantity), "updated_at": time.Now()})
	if update.Error != nil {
		return 0, update.Error
	}
	if update.RowsAffected != 1 {
		return 0, checkout.ErrStock
	}
	return order.ID, nil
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
