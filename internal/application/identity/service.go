package identity

import (
	"context"
	"errors"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/security"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"time"
)

var ErrUnauthorized = errors.New("unauthorized")

type Service struct {
	Repo   ports.Identity
	Tokens security.Manager
}

func (s Service) Login(ctx context.Context, kind, email, password string) (map[string]any, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	var id uint64
	var name string
	if kind == "admin" {
		a, e := s.Repo.AdminByEmail(ctx, email)
		if e != nil || bcrypt.CompareHashAndPassword([]byte(a.Password), []byte(password)) != nil {
			return nil, ErrUnauthorized
		}
		id = a.ID
		name = a.Name
		if e := s.Repo.SaveAdminLogin(ctx, id); e != nil {
			return nil, e
		}
		tok, e := s.Tokens.Issue(id, kind)
		if e != nil {
			return nil, e
		}
		menus := []map[string]any{}
		for _, role := range a.Roles {
			for _, m := range role.Menus {
				menus = append(menus, map[string]any{"id": m.ID, "name": m.Name, "route": m.URL})
			}
		}
		return map[string]any{"id": id, "name": name, "email": a.Email, "role": a.Roles, "menus": menus, "token": tok}, nil
	}
	a, e := s.Repo.CustomerByEmail(ctx, email)
	if e != nil || bcrypt.CompareHashAndPassword([]byte(a.Password), []byte(password)) != nil {
		return nil, ErrUnauthorized
	}
	id = a.ID
	name = a.Name
	tok, e := s.Tokens.Issue(id, "customer")
	if e != nil {
		return nil, e
	}
	return map[string]any{"id": id, "username": name, "email": a.Email, "token": tok}, nil
}
func (s Service) Authenticate(ctx context.Context, kind, raw string) (uint64, security.Claims, error) {
	id, claims, e := s.Tokens.Verify(raw, kind)
	if e != nil {
		return 0, claims, ErrUnauthorized
	}
	revoked, e := s.Repo.IsRevoked(ctx, claims.ID)
	if e != nil {
		return 0, claims, e
	}
	if revoked {
		return 0, claims, ErrUnauthorized
	}
	if kind == "admin" {
		_, e = s.Repo.AdminByID(ctx, id)
	} else {
		_, e = s.Repo.CustomerByID(ctx, id)
	}
	if e != nil {
		return 0, claims, ErrUnauthorized
	}
	return id, claims, nil
}
func (s Service) Logout(ctx context.Context, claims security.Claims) error {
	if claims.ExpiresAt == nil {
		return ErrUnauthorized
	}
	return s.Repo.Revoke(ctx, claims.ID, claims.ExpiresAt.Unix())
}
func Hash(password string) (string, error) {
	if len(password) < 6 {
		return "", errors.New("password length must be >= 6")
	}
	b, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), e
}
func (s Service) ChangePassword(ctx context.Context, kind string, id uint64, old, newPassword string, update func(string) error) error {
	var hash string
	if kind == "admin" {
		a, e := s.Repo.AdminByID(ctx, id)
		if e != nil {
			return ErrUnauthorized
		}
		hash = a.Password
	} else {
		a, e := s.Repo.CustomerByID(ctx, id)
		if e != nil {
			return ErrUnauthorized
		}
		hash = a.Password
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(old)) != nil {
		return errors.New("Password lama salah")
	}
	next, e := Hash(newPassword)
	if e != nil {
		return e
	}
	return update(next)
}

var _ = time.Now
