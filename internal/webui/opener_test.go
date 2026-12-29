package webui

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAutomaticLaunchSingleUse(t *testing.T) {
	const host = "local.test"
	h, err := NewHandler(Options{Root: t.TempDir()}, host)
	if err != nil {
		t.Fatal(err)
	}
	const origin = "http://" + host
	ticket := strings.TrimPrefix(h.AutomaticLaunchURL(), origin+"/#launch=")
	if ticket == "" || strings.Contains(h.AutomaticLaunchURL(), h.token) {
		t.Fatal("expected a separate launch credential")
	}
	call := func(value, from string) int {
		r := httptest.NewRequest("POST", origin+"/api/unlock", nil)
		r.Header.Set("Origin", from)
		r.Header.Set("Authorization", "Bearer "+value)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code == 200 && !strings.Contains(w.Body.String(), h.token) {
			t.Error("missing private access in exchange")
		}
		return w.Code
	}
	if call(ticket, "") != 403 || call("invalid", origin) != 401 {
		t.Fatal("an invalid exchange succeeded")
	}
	h.started = time.Now().Add(-3 * time.Minute)
	if call(ticket, origin) != 401 {
		t.Fatal("automatic link did not expire")
	}
	h.started = time.Now()
	if call(ticket, origin) != 200 || call(ticket, origin) != 401 {
		t.Fatal("automatic launch must work once")
	}
}
