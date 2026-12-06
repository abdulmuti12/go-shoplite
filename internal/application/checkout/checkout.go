package checkout

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

const MaxRupiah = 1<<53 - 1

var (
	ErrInput   = errors.New("Data checkout tidak valid.")
	ErrAddress = errors.New("Alamat pengiriman tidak ditemukan.")
	ErrProduct = errors.New("Produk sudah tidak tersedia.")
	ErrStock   = errors.New("Stok produk tidak mencukupi.")
	ErrPrice   = errors.New("Harga produk berubah. Muat ulang checkout untuk melihat harga terbaru.")
	ErrRequest = errors.New("Permintaan checkout ini sudah dipakai untuk pesanan berbeda.")
	ErrAccount = errors.New("Checkout hanya tersedia untuk akun yang aktif.")
	ErrReceipt = errors.New("Pesanan tidak ditemukan.")
	requestID  = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	phone      = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{6,23}$`)
	nonDigit   = regexp.MustCompile(`[^0-9]`)
	postalCode = regexp.MustCompile(`^[0-9]{5}$`)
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
}

type Receipt struct {
	RequestID       string  `json:"request_id"`
	OrderCode       string  `json:"order_code"`
	ProductName     string  `json:"product_name"`
	Quantity        int32   `json:"quantity"`
	UnitPrice       int64   `json:"unit_price"`
	Subtotal        int64   `json:"subtotal"`
	Status          string  `json:"status"`
	ShippingAddress Address `json:"shipping_address"`
}

type Repository interface {
	Place(context.Context, uint64, Input) (Receipt, bool, error)
	Receipt(context.Context, uint64, string) (Receipt, error)
}

func ValidRequestID(id string) bool { return requestID.MatchString(id) }

func (in *Input) Validate() error {
	if !ValidRequestID(in.RequestID) || in.ProductID == 0 || in.ProductID > MaxRupiah ||
		in.Quantity < 1 || in.ExpectedPrice < 1 || in.ExpectedPrice > MaxRupiah/int64(in.Quantity) ||
		in.AddressID > MaxRupiah || (in.AddressID == 0) == (in.ShippingAddress == nil) {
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
