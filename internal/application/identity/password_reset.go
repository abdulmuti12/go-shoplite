package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
	"time"
)

var ErrBadResetToken = errors.New("token invalid or expired")

type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}
type ResetService struct {
	Repo     ports.PasswordResets
	Mailer   Mailer
	ResetURL string
}

func (s ResetService) Request(ctx context.Context, email string) error {
	token := make([]byte, 32)
	if _, e := rand.Read(token); e != nil {
		return e
	}
	raw := hex.EncodeToString(token)
	sum := sha256.Sum256([]byte(raw))
	if e := s.Repo.SaveReset(ctx, email, hex.EncodeToString(sum[:]), time.Now().Add(time.Hour)); e != nil {
		return e
	}
	link := s.ResetURL + "?token=" + raw + "&email=" + email
	return s.Mailer.Send(ctx, email, "Reset password admin", fmt.Sprintf("Link reset password Anda: %s\nBerlaku 60 menit.", link))
}
func (s ResetService) Reset(ctx context.Context, email, raw, newPassword string) error {
	expected, expires, e := s.Repo.GetReset(ctx, email)
	if e != nil || time.Now().After(expires) {
		return ErrBadResetToken
	}
	got := sha256.Sum256([]byte(raw))
	a, e := hex.DecodeString(expected)
	if e != nil || subtle.ConstantTimeCompare(a, got[:]) != 1 {
		return ErrBadResetToken
	}
	hash, e := Hash(newPassword)
	if e != nil {
		return e
	}
	if e = s.Repo.SetAdminPassword(ctx, email, hash); e != nil {
		return e
	}
	return s.Repo.DeleteReset(ctx, email)
}
