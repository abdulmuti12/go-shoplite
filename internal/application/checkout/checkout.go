package checkout

import (
	"context"
	"errors"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
)

const MaxRupiah = entity.MaxRupiah
const MaxItems = 20

// Payment status values stored on the transaction row. They mirror the states
// a payment provider callback will eventually drive, so manual testing now and
// bank integration later share the same vocabulary.
const (
	PaymentWaiting = "waiting-payment"
	PaymentPaid    = "paid"
	PaymentManual  = "paid-manual"
	PaymentFailed  = "failed"
	PaymentRefund  = "refunded"
	PaymentCancel  = "cancel"
)

var paymentStatuses = map[string]struct{}{
	PaymentWaiting: {}, PaymentPaid: {}, PaymentManual: {}, PaymentFailed: {}, PaymentRefund: {}, PaymentCancel: {},
}

// ValidPaymentStatus reports whether s is one of the allowed payment statuses.
func ValidPaymentStatus(s string) bool {
	_, ok := paymentStatuses[s]
	return ok
}

var (
	ErrInput              = errors.New("Data checkout tidak valid.")
	ErrAddress            = errors.New("Alamat pengiriman tidak ditemukan.")
	ErrProduct            = errors.New("Produk sudah tidak tersedia.")
	ErrStock              = errors.New("Stok produk tidak mencukupi.")
	ErrPrice              = errors.New("Harga produk berubah. Muat ulang checkout untuk melihat harga terbaru.")
	ErrRequest            = errors.New("Permintaan checkout ini sudah dipakai untuk pesanan berbeda.")
	ErrAccount            = errors.New("Checkout hanya tersedia untuk akun yang aktif.")
	ErrReceipt            = errors.New("Pesanan tidak ditemukan.")
	ErrPaymentTransaction = errors.New("Transaksi pembayaran tidak ditemukan.")
	ErrPaymentNotWaiting  = errors.New("Hanya transaksi yang menunggu pembayaran yang dapat dikonfirmasi.")
	requestID             = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	phone                 = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{6,23}$`)
	nonDigit              = regexp.MustCompile(`[^0-9]`)
	postalCode            = regexp.MustCompile(`^[0-9]{5}$`)
)

type Address struct {
	RecipientName string `json:"recipient_name"`
	Phone         string `json:"phone"`
	AddressLine   string `json:"address_line"`
	City          string `json:"city"`
	Province      string `json:"province"`
	PostalCode    string `json:"postal_code"`
}

type Input struct {
	RequestID       string   `json:"request_id"`
	ProductID       uint64   `json:"product_id"`
	Quantity        int32    `json:"quantity"`
	ExpectedPrice   int64    `json:"expected_unit_price"`
	AddressID       uint64   `json:"address_id"`
	ShippingAddress *Address `json:"shipping_address"`
	Items           []Item   `json:"items,omitempty"`
	ShippingCost    int64    `json:"shipping_cost,omitempty"`
	ShippingCourier string   `json:"shipping_courier,omitempty"`
	ShippingService string   `json:"shipping_service,omitempty"`
	ShippingName    string   `json:"shipping_service_name,omitempty"`
	ShippingETD     string   `json:"shipping_etd,omitempty"`
}

type Item struct {
	ProductID     uint64 `json:"product_id"`
	Quantity      int32  `json:"quantity"`
	ExpectedPrice int64  `json:"expected_unit_price"`
}

type ReceiptItem struct {
	BasePrice       int64   `json:"base_price,omitempty"`
	DiscountPercent float64 `json:"discount_percent,omitempty"`
	ProductID       uint64  `json:"product_id"`
	OrderCode       string  `json:"order_code"`
	ProductName     string  `json:"product_name"`
	Quantity        int32   `json:"quantity"`
	UnitPrice       int64   `json:"unit_price"`
	Subtotal        int64   `json:"subtotal"`
}

type Receipt struct {
	Fulfillment
	TransactionCode string        `json:"transaction_code"`
	RequestID       string        `json:"request_id"`
	OrderCode       string        `json:"order_code"`
	ProductName     string        `json:"product_name"`
	Quantity        int32         `json:"quantity"`
	UnitPrice       int64         `json:"unit_price"`
	Subtotal        int64         `json:"subtotal"`
	Status          string        `json:"status"`
	PaymentStatus   string        `json:"payment_status"`
	ShippingAddress Address       `json:"shipping_address"`
	Items           []ReceiptItem `json:"items,omitempty"`
	ShippingCost    int64         `json:"shipping_cost"`
	ShippingCourier string        `json:"shipping_courier,omitempty"`
	ShippingService string        `json:"shipping_service,omitempty"`
	ShippingName    string        `json:"shipping_service_name,omitempty"`
	ShippingETD     string        `json:"shipping_etd,omitempty"`
	TotalPayment    int64         `json:"total_payment"`
}

type Repository interface {
	Place(context.Context, uint64, Input) (Receipt, bool, error)
	Receipt(context.Context, uint64, string) (Receipt, error)
	History(context.Context, uint64, int) (OrderHistory, error)
}

const HistoryPageSize = 10

type OrderSummary struct {
	Fulfillment
	RequestID       string        `json:"request_id"`
	TransactionCode string        `json:"transaction_code"`
	OrderCode       string        `json:"order_code"`
	ProductName     string        `json:"product_name"`
	Quantity        int32         `json:"quantity"`
	Subtotal        int64         `json:"subtotal"`
	ShippingCost    int64         `json:"shipping_cost"`
	TotalPayment    int64         `json:"total_payment"`
	Status          string        `json:"status"`
	PaymentStatus   string        `json:"payment_status"`
	Items           []ReceiptItem `json:"items,omitempty"`
}

type OrderHistory struct {
	Orders  []OrderSummary `json:"orders"`
	Page    int            `json:"page"`
	HasMore bool           `json:"has_more"`
}

type PaymentConfirmer interface {
	ConfirmPayment(context.Context, uint64) (map[string]any, error)
}

func ValidRequestID(id string) bool { return requestID.MatchString(id) }

func (in Input) LineItems() []Item {
	if in.Items != nil {
		return in.Items
	}
	return []Item{{ProductID: in.ProductID, Quantity: in.Quantity, ExpectedPrice: in.ExpectedPrice}}
}

func (in *Input) Validate() error {
	if !ValidRequestID(in.RequestID) || in.AddressID > MaxRupiah || (in.AddressID == 0) == (in.ShippingAddress == nil) {
		return ErrInput
	}
	if in.ShippingCost < 0 || in.ShippingCost > MaxRupiah {
		return ErrInput
	}
	for _, value := range []string{in.ShippingCourier, in.ShippingService, in.ShippingName, in.ShippingETD} {
		if utf8.RuneCountInString(value) > 100 {
			return ErrInput
		}
	}
	if in.ShippingCost > 0 && (strings.TrimSpace(in.ShippingCourier) == "" || strings.TrimSpace(in.ShippingService) == "" || strings.TrimSpace(in.ShippingName) == "") {
		return ErrInput
	}
	if in.Items != nil && (len(in.Items) == 0 || len(in.Items) > MaxItems ||
		in.ProductID != 0 || in.Quantity != 0 || in.ExpectedPrice != 0) {
		return ErrInput
	}
	items := in.LineItems()
	var total, units int64
	for _, item := range items {
		if item.ProductID < 1 || item.ProductID > MaxRupiah || item.Quantity < 1 ||
			item.ExpectedPrice < 0 || item.ExpectedPrice > MaxRupiah/int64(item.Quantity) {
			return ErrInput
		}
		subtotal := int64(item.Quantity) * item.ExpectedPrice
		if subtotal > MaxRupiah-total {
			return ErrInput
		}
		total += subtotal
		units += int64(item.Quantity)
		if units > math.MaxInt32 {
			return ErrInput
		}
	}
	// A stable line order preserves idempotency and gives every checkout the
	// same product lock order.
	sort.Slice(items, func(i, j int) bool { return items[i].ProductID < items[j].ProductID })
	for i := 1; i < len(items); i++ {
		if items[i].ProductID == items[i-1].ProductID {
			return ErrInput
		}
	}
	if total > MaxRupiah-in.ShippingCost {
		return ErrInput
	}
	if a := in.ShippingAddress; a != nil {
		for _, field := range []*string{&a.RecipientName, &a.Phone, &a.AddressLine, &a.City, &a.Province, &a.PostalCode} {
			*field = strings.TrimSpace(*field)
			if *field == "" {
				return ErrInput
			}
		}
		digits := len(nonDigit.ReplaceAllString(a.Phone, ""))
		if utf8.RuneCountInString(a.RecipientName) > 100 || utf8.RuneCountInString(a.AddressLine) > 500 ||
			utf8.RuneCountInString(a.City) > 100 || utf8.RuneCountInString(a.Province) > 100 ||
			digits < 7 || digits > 15 || !phone.MatchString(a.Phone) || !postalCode.MatchString(a.PostalCode) {
			return ErrInput
		}
	}
	return nil
}
