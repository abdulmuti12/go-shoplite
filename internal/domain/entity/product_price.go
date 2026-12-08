package entity

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

const MaxRupiah = 1<<53 - 1
const fullDiscount = 10_000

type Discount int64

var (
	ErrDiscount    = errors.New("Diskon harus antara 0 dan 100 dengan maksimal dua angka desimal.")
	discountFormat = regexp.MustCompile(`^[0-9]{1,3}(\.[0-9]{1,2})?$`)
)

func ParseDiscount(value string) (Discount, error) {
	value = strings.TrimSpace(value)
	if !discountFormat.MatchString(value) {
		return 0, ErrDiscount
	}
	whole, fractional, _ := strings.Cut(value, ".")
	points, _ := strconv.ParseInt(whole+(fractional + "00")[:2], 10, 64)
	if points > fullDiscount {
		return 0, ErrDiscount
	}
	return Discount(points), nil
}

func (discount Discount) Percent() float64 {
	return float64(discount) / 100
}

func (discount Discount) SalePrice(price int64) int64 {
	remaining := fullDiscount - int64(discount)
	// Split the multiplication to avoid overflow and round to the nearest rupiah.
	return price/fullDiscount*remaining + (price%fullDiscount*remaining+fullDiscount/2)/fullDiscount
}
