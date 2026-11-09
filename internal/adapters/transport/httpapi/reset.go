package httpapi

import (
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/identity"
	"net/http"
	"strings"
)

func (h *Handler) passwordReset(w http.ResponseWriter, r *http.Request, act string) {
	b, e := parseJSON(r)
	if e != nil {
		writeErr(w, 422, "Validasi Gagal", e.Error())
		return
	}
	email := strings.ToLower(strings.TrimSpace(str(b["email"])))
	if !validEmail(email) {
		writeErr(w, 422, "Validasi Gagal", "email tidak valid")
		return
	}
	if act == "forgot-password" {
		// Do not disclose whether this address is an admin account.
		if _, e := h.Identity.Repo.AdminByEmail(r.Context(), email); e != nil {
			success(w, nil, "Reset link berhasil dikirim.")
			return
		}
		if e = h.Reset.Request(r.Context(), email); e != nil {
			h.handleError(w, e)
			return
		}
		success(w, nil, "Reset link berhasil dikirim.")
		return
	}
	if str(b["password"]) != str(b["password_confirmation"]) || len(str(b["password"])) < 8 {
		writeErr(w, 422, "Validasi Gagal", "password confirmation/minimum 8 character gagal")
		return
	}
	e = h.Reset.Reset(r.Context(), email, str(b["token"]), str(b["password"]))
	if e != nil {
		if e == identity.ErrBadResetToken {
			writeErr(w, 400, "Reset Gagal", "Token tidak valid atau sudah kadaluarsa.")
			return
		}
		h.handleError(w, e)
		return
	}
	success(w, nil, "Password berhasil direset.")
}
