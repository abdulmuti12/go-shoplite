package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/identity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"strings"
	"time"
)

func validEmail(s string) bool { a, e := mail.ParseAddress(s); return e == nil && a.Address == s }
func (h *Handler) auth(w http.ResponseWriter, r *http.Request, action string) {
	var body map[string]any
	var e error
	if r.Method == "POST" {
		body, e = parseJSON(r)
		if e != nil {
			writeErr(w, 422, "Validation Error", e.Error())
			return
		}
	}
	ctx := r.Context()
	actor := ActorFrom(ctx)
	switch action {
	case "admin-login", "customer-login":
		kind := "customer"
		if action == "admin-login" {
			kind = "admin"
		}
		result, e := h.Identity.Login(ctx, kind, str(body["email"]), str(body["password"]))
		if e != nil {
			if errors.Is(e, identity.ErrUnauthorized) {
				if kind == "customer" {
					jsonOut(w, 401, map[string]any{"success": false, "message": "Invalid credentials"})
				} else {
					writeErr(w, 401, "Unauthorized", "Email atau password salah")
				}
				return
			}
			h.handleError(w, e)
			return
		}
		msg := "Login Success"
		if kind == "admin" {
			msg = "Login berhasil"
		}
		success(w, result, msg)
	case "admin-me":
		a, e := h.Identity.Repo.AdminByID(ctx, actor.ID)
		if e != nil {
			h.handleError(w, e)
			return
		}
		var role any
		if len(a.Roles) > 0 {
			role = a.Roles[0].Name
		}
		success(w, map[string]any{"id": a.ID, "name": a.Name, "email": a.Email, "status": a.Status, "last_login": a.LastLogin, "role": role, "created_at": a.CreatedAt, "updated_at": a.UpdatedAt}, "Data user")
	case "customer-me":
		a, e := h.Identity.Repo.CustomerByID(ctx, actor.ID)
		if e != nil {
			h.handleError(w, e)
			return
		}
		success(w, map[string]any{"id": a.ID, "name": a.Name, "full_name": a.FullName, "email": a.Email, "phone_number": a.PhoneNumber, "avatar": a.Avatar, "provider": a.Provider, "email_verified_at": a.EmailVerifiedAt, "status": a.Status}, "Data user")
	case "register":
		email, name, phone, pwd := strings.ToLower(strings.TrimSpace(str(body["email"]))), strings.TrimSpace(str(body["name"])), strings.TrimSpace(str(body["phone_number"])), str(body["password"])
		if name == "" || !validEmail(email) || phone == "" || len(phone) > 15 || len(pwd) < 6 || pwd != str(body["confirm_password"]) {
			writeErr(w, 422, "Validation Error", "Invalid name, email, phone_number or password confirmation")
			return
		}
		if _, e := h.Identity.Repo.CustomerByEmail(ctx, email); e == nil {
			duplicate(w, "email", "Registration Failed. Email is already registered", "Email sudah terdaftar, silakan gunakan email lain.")
			return
		}
		if a, e := h.CRUD.Repo.All(ctx, "customers", map[string]any{"phone_number": phone}); e == nil && len(a) > 0 {
			duplicate(w, "phone_number", "Registration Failed. Phone number is already registered", "Nomor telepon sudah terdaftar, silakan gunakan nomor lain.")
			return
		}
		hash, e := identity.Hash(pwd)
		if e != nil {
			writeErr(w, 422, "Validation Error", e.Error())
			return
		}
		full := str(body["full_name"])
		if full == "" {
			full = name
		}
		row, e := h.CRUD.Save(ctx, "customers", nil, map[string]any{"name": name, "full_name": full, "email": email, "phone_number": phone, "password": hash, "status": "active", "time": time.Now()})
		if e != nil {
			h.handleError(w, e)
			return
		}
		id := uintID(row["id"])
		if id == 0 {
			a, e := h.Identity.Repo.CustomerByEmail(ctx, email)
			if e != nil {
				h.handleError(w, e)
				return
			}
			id = a.ID
		}
		tok, e := h.Identity.Tokens.Issue(id, "customer")
		if e != nil {
			h.handleError(w, e)
			return
		}
		success(w, map[string]any{"id": id, "username": name, "email": email, "token": tok}, "Register customer berhasil")
	case "logout":
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		_, claims, e := h.Identity.Tokens.Verify(raw, actor.Kind)
		if e != nil {
			writeErr(w, 401, "Unauthorized", "Token invalid")
			return
		}
		if e = h.Identity.Logout(ctx, claims); e != nil {
			h.handleError(w, e)
			return
		}
		success(w, nil, "Logout berhasil")
	case "change-password":
		if str(body["new_password"]) != str(body["confirm_password"]) {
			writeErr(w, 422, "Validation Error", "confirm_password tidak cocok")
			return
		}
		pw := str(body["new_password"])
		if len(pw) < 6 {
			writeErr(w, 422, "Validation Error", "new_password terlalu pendek")
			return
		}
		e := h.Identity.ChangePassword(ctx, actor.Kind, actor.ID, str(body["old_password"]), pw, func(hash string) error {
			table := "customers"
			if actor.Kind == "admin" {
				table = "admins"
			}
			_, e := h.CRUD.Save(ctx, table, actor.ID, map[string]any{"password": hash})
			return e
		})
		if e != nil {
			writeErr(w, 401, "Password lama salah", e.Error())
			return
		}
		success(w, nil, "Password berhasil diubah")
	case "social-register", "social-login":
		h.social(w, r, action, body)
	}
}
func duplicate(w http.ResponseWriter, field, message, detail string) {
	jsonOut(w, 409, map[string]any{"success": false, "message": message, "errors": map[string]any{field: []string{detail}}, "duplicate_fields": []string{field}, "status": 409})
}
func (h *Handler) social(w http.ResponseWriter, r *http.Request, action string, body map[string]any) {
	if str(body["provider"]) != "google" {
		writeErr(w, 422, "Validation Error", "provider must be google")
		return
	}
	idToken := str(body["id_token"])
	if idToken == "" && action == "social-register" && str(body["code"]) != "" {
		form := url.Values{"code": {str(body["code"])}, "client_id": {os.Getenv("GOOGLE_CLIENT_ID")}, "client_secret": {os.Getenv("GOOGLE_CLIENT_SECRET")}, "redirect_uri": {"postmessage"}, "grant_type": {"authorization_code"}}
		req, e := http.NewRequestWithContext(r.Context(), "POST", "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
		if e != nil {
			h.handleError(w, e)
			return
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response, e := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if e == nil {
			defer response.Body.Close()
			if response.StatusCode == 200 {
				var token map[string]any
				_ = json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&token)
				idToken = str(token["id_token"])
			}
		}
	}
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	if clientID == "" || idToken == "" {
		writeErr(w, 401, "Unauthorized", "Google token tidak valid")
		return
	}
	request, e := http.NewRequestWithContext(r.Context(), "GET", "https://oauth2.googleapis.com/tokeninfo?id_token="+url.QueryEscape(idToken), nil)
	if e != nil {
		h.handleError(w, e)
		return
	}
	resp, e := (&http.Client{Timeout: 10 * time.Second}).Do(request)
	if e != nil {
		writeErr(w, 401, "Unauthorized", "Google token tidak valid")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		writeErr(w, 401, "Unauthorized", "Google token tidak valid")
		return
	}
	var token map[string]any
	if e = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&token); e != nil {
		writeErr(w, 401, "Unauthorized", "Google token tidak valid")
		return
	}
	email, providerID := strings.ToLower(str(token["email"])), str(token["sub"])
	if str(token["aud"]) != clientID || (str(token["iss"]) != "accounts.google.com" && str(token["iss"]) != "https://accounts.google.com") || providerID == "" || !validEmail(email) || str(token["email_verified"]) != "true" {
		writeErr(w, 401, "Unauthorized", "Google token tidak valid")
		return
	}
	a, e := h.Identity.Repo.CustomerByEmail(r.Context(), email)
	if e != nil {
		if action == "social-login" {
			writeErr(w, 401, "Unauthorized", "Akun social belum terdaftar. Silakan register social terlebih dahulu.")
			return
		}
		rnd := make([]byte, 8)
		if _, e = rand.Read(rnd); e != nil {
			h.handleError(w, e)
			return
		}
		password, e := identity.Hash(hex.EncodeToString(rnd) + "random")
		if e != nil {
			h.handleError(w, e)
			return
		}
		name := str(token["name"])
		if name == "" {
			name = "Google User"
		}
		phone := str(body["phone_number"])
		if phone == "" {
			phone = "9" + hex.EncodeToString(rnd)[:13]
		}
		values := map[string]any{"name": name, "full_name": name, "email": email, "phone_number": phone, "password": password, "provider": "google", "provider_id": providerID, "avatar": str(token["picture"]), "status": "active", "email_verified_at": time.Now(), "time": time.Now()}
		_, e = h.CRUD.Save(r.Context(), "customers", nil, values)
		if e != nil {
			h.handleError(w, e)
			return
		}
		a, e = h.Identity.Repo.CustomerByEmail(r.Context(), email)
		if e != nil {
			h.handleError(w, e)
			return
		}
	} else if a.ProviderID != nil && *a.ProviderID != "" && *a.ProviderID != providerID {
		writeErr(w, 401, "Unauthorized", "Akun terhubung ke identitas Google yang berbeda")
		return
	}
	tokenJWT, e := h.Identity.Tokens.Issue(a.ID, "customer")
	if e != nil {
		h.handleError(w, e)
		return
	}
	provider := "google"
	msg := "Social auth customer berhasil"
	if action == "social-login" {
		msg = "Social login customer berhasil"
	}
	success(w, map[string]any{"id": a.ID, "username": a.Name, "email": a.Email, "provider": provider, "token": tokenJWT}, msg)
}

var _ = fmt.Sprintf
var _ = entity.Admin{}
