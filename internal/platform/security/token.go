package security

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"strconv"
	"time"
)

type Manager struct {
	Secret []byte
	TTL    time.Duration
	Issuer string
}
type Claims struct {
	Type string `json:"typ,omitempty"`
	jwt.RegisteredClaims
}

func (m Manager) Issue(id uint64, kind string) (string, error) {
	bytes := make([]byte, 20)
	if _, e := rand.Read(bytes); e != nil {
		return "", e
	}
	now := time.Now()
	c := Claims{Type: kind, RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatUint(id, 10), Issuer: m.Issuer, IssuedAt: jwt.NewNumericDate(now), NotBefore: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(m.TTL)), ID: hex.EncodeToString(bytes)}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(m.Secret)
}
func (m Manager) Verify(raw string, expectedKind string) (uint64, Claims, error) {
	c := Claims{}
	token, err := jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithLeeway(5*time.Second)).ParseWithClaims(raw, &c, func(t *jwt.Token) (any, error) { return m.Secret, nil })
	if err != nil || !token.Valid {
		return 0, c, errors.New("invalid or expired token")
	}
	if c.Type != expectedKind {
		return 0, c, errors.New("token guard mismatch")
	}
	id, e := strconv.ParseUint(c.Subject, 10, 64)
	if e != nil || id == 0 {
		return 0, c, fmt.Errorf("invalid subject")
	}
	return id, c, nil
}
