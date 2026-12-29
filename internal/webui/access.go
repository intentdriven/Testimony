package webui

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// Each listener has its own private link. Fragments are consumed by the
// page, so normal HTTP requests and server logs never contain the link.
type Handler struct {
	serve   http.Handler
	host    string
	key     [32]byte
	token   string
	started time.Time
	used    atomic.Bool
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.serve.ServeHTTP(w, r)
}

func newAccess(host string) (*Handler, error) {
	h := &Handler{host: host, started: time.Now()}
	if _, err := rand.Read(h.key[:]); err != nil {
		return nil, err
	}
	// A separate 192-bit tab credential fits on an 80-column terminal
	// with the label. The signing key stays in the server.
	h.token = h.sign("tab")[:32]
	return h, nil
}

// LaunchURL is private. Show it only to the person starting the server.
func (h *Handler) LaunchURL() string {
	return "http://" + h.host + "/#access=" + h.token
}

func (h *Handler) sign(text string) string {
	mac := hmac.New(sha256.New, h.key[:])
	mac.Write([]byte(text))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// AutomaticLaunchURL keeps reusable credentials out of the platform opener.
// The browser exchanges this short-lived fragment once, from the local origin.
func (h *Handler) AutomaticLaunchURL() string {
	return "http://" + h.host + "/#launch=" + h.sign("launch")
}

func (h *Handler) unlock(w http.ResponseWriter, r *http.Request) {
	if time.Since(h.started) > 2*time.Minute || !bearer(r, h.sign("launch")) || !h.used.CompareAndSwap(false, true) {
		needLink(w)
		return
	}
	sendJSON(w, map[string]string{"access": h.token})
}

func bearer(r *http.Request, key string) bool {
	value, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return ok && hmac.Equal([]byte(value), []byte(key))
}

func needLink(w http.ResponseWriter) {
	http.Error(w, "Open the full private link from the terminal running Testimony.", http.StatusUnauthorized)
}

// Native media elements, range requests and downloads cannot attach the
// tab's authorization header. Grant read access only to that resource and
// the exact choice in its query, never to the whole library.
func (h *Handler) download(id, resource, query string) string {
	path := "/api/sessions/" + id + "/" + resource
	ticket := h.sign("read\x00" + path + "\x00" + query)
	if query != "" {
		query += "&"
	}
	return (&url.URL{Path: path, RawQuery: query + "ticket=" + ticket}).String()
}

func (h *Handler) authorize(api http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if bearer(r, h.token) {
			api.ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			query, ticket, ok := strings.Cut("&"+r.URL.RawQuery, "&ticket=")
			query = strings.TrimPrefix(query, "&")
			if ok && hmac.Equal([]byte(ticket), []byte(h.sign("read\x00"+r.URL.Path+"\x00"+query))) {
				r.URL.RawQuery = query
				api.ServeHTTP(w, r)
				return
			}
		}
		needLink(w)
	}
}
