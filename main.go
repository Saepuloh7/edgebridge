// nopol-api — HTTP API di atas userbot Telegram (nopol-bridge).
// Kontrak sama seperti API Pajak/AHU: IP:port publik + header api-key.
package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type route struct{ path, param string }

var routes = map[string]route{
	"nopol": {"/nopol", "nopol"},
	"noka":  {"/noka", "rangka"},
	"nosin": {"/nosin", "mesin"},
	"nik":   {"/nik", "nik"},
	"nama":  {"/nama", "nama"},
}

var (
	bridgeURL = env("BRIDGE_URL", "http://127.0.0.1:8765")
	apiKeys   = splitKeys(env("API_KEYS", ""))
	client    = &http.Client{Timeout: 75 * time.Second}
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func splitKeys(s string) []string {
	var out []string
	for _, k := range strings.Split(s, ",") {
		if k = strings.TrimSpace(k); k != "" {
			out = append(out, k)
		}
	}
	return out
}

// keyName returns the client label for a matching key, "" when none match.
func keyName(got string) string {
	for i, k := range apiKeys {
		if subtle.ConstantTimeCompare([]byte(got), []byte(k)) == 1 {
			return fmt.Sprintf("key%d", i+1)
		}
	}
	return ""
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("api-key")
		if got == "" {
			got = r.Header.Get("X-API-Key")
		}
		name := keyName(got)
		if name == "" {
			jsonErr(w, 401, "invalid or missing api-key")
			return
		}
		next(w, withClient(r, name))
	}
}

type ctxKey struct{}

func withClient(r *http.Request, name string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), ctxKey{}, name))
}

func clientOf(r *http.Request) string {
	if v, ok := r.Context().Value(ctxKey{}).(string); ok {
		return v
	}
	return "?"
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": msg})
}

func lookup(w http.ResponseWriter, r *http.Request, kind, value string) {
	rt, ok := routes[kind]
	if !ok {
		jsonErr(w, 404, "unknown lookup: "+kind)
		return
	}
	if value == "" {
		jsonErr(w, 400, "query parameter value is required")
		return
	}
	if kind == "nik" && (len(value) != 16 || strings.Trim(value, "0123456789") != "") {
		jsonErr(w, 400, "nik must be 16 digits")
		return
	}

	target := fmt.Sprintf("%s%s?%s=%s", bridgeURL, rt.path, rt.param, url.QueryEscape(value))
	start := time.Now()
	resp, err := client.Get(target)
	status := 0
	if resp != nil {
		status = resp.StatusCode
	}
	log.Printf("client=%s kind=%s value=%q status=%d dur=%s err=%v",
		clientOf(r), kind, value, status, time.Since(start).Round(time.Millisecond), err)

	if err != nil {
		jsonErr(w, 504, "bridge unreachable: "+err.Error())
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})

	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		c := &http.Client{Timeout: 5 * time.Second}
		resp, err := c.Get(bridgeURL + "/health")
		if err != nil || resp.StatusCode >= 300 {
			jsonErr(w, 503, "bridge down")
			if resp != nil {
				resp.Body.Close()
			}
			return
		}
		resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true,"bridge":"up"}`))
	})

	mux.HandleFunc("GET /api/v1/kendaraan/{kind}", auth(func(w http.ResponseWriter, r *http.Request) {
		lookup(w, r, r.PathValue("kind"), r.URL.Query().Get("value"))
	}))

	// Kompatibilitas: POST /api/v1/kendaraan/search {"nopol|noka|nosin|nik|nama": "..."}
	mux.HandleFunc("POST /api/v1/kendaraan/search", auth(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
			jsonErr(w, 400, "invalid JSON body")
			return
		}
		for _, k := range []string{"nopol", "noka", "nosin", "nik", "nama"} {
			if v := strings.TrimSpace(in[k]); v != "" {
				lookup(w, r, k, v)
				return
			}
		}
		jsonErr(w, 400, "body must contain one of nopol/noka/nosin/nik/nama")
	}))

	if len(apiKeys) == 0 {
		log.Fatal("API_KEYS is empty — refusing to start unauthenticated")
	}
	addr := env("LISTEN", "0.0.0.0:8001")
	log.Printf("nopol-api on %s -> bridge %s (%d key(s))", addr, bridgeURL, len(apiKeys))
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
