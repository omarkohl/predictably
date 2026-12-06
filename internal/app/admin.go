package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

var (
	ErrWrongPassword = errors.New("wrong password")
	ErrNotLoggedIn   = errors.New("not logged in")
)

const AdminSessionLifetime = 30 * 24 * time.Hour

type AdminSession struct {
	Token   string
	Expires time.Time
}

// The limit is global: behind a proxy every request has the same address.
const everyone = 0

// LogIn compares hashes, so the comparison takes the same time whatever the
// length of the password.
func (a *App) LogIn(password string) (AdminSession, error) {
	now := a.clock.Now()
	if !a.loginTries.take(everyone, now) {
		return AdminSession{}, ErrTooManyLogins
	}
	given := sha256.Sum256([]byte(password))
	if subtle.ConstantTimeCompare(given[:], a.adminPassword[:]) != 1 {
		return AdminSession{}, ErrWrongPassword
	}
	a.loginTries.forgive(everyone, now)
	expires := now.Add(AdminSessionLifetime).Truncate(time.Second)
	payload := strconv.FormatInt(expires.Unix(), 10)
	return AdminSession{Token: payload + "." + a.sign(payload), Expires: expires}, nil
}

func (a *App) AdminSessionStatus(token string) error {
	return a.requireAdmin(token)
}

func (a *App) requireAdmin(token string) error {
	payload, signature, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(signature), []byte(a.sign(payload))) {
		return ErrNotLoggedIn
	}
	expires, err := strconv.ParseInt(payload, 10, 64)
	if err != nil || !a.clock.Now().Before(time.Unix(expires, 0)) {
		return ErrNotLoggedIn
	}
	return nil
}

func (a *App) sign(payload string) string {
	mac := hmac.New(sha256.New, a.sessionKey)
	mac.Write([]byte("admin." + payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
