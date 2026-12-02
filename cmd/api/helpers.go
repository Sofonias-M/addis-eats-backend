package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"unicode"
)

var errInvalidID = errors.New("invalid id format")

type envelope map[string]any

// loggerFrom retrieves the request-scoped *slog.Logger from context.
// Safe fallback: Returns slog.Default() if context is missing a logger, avoiding nil pointer panics
func loggerFrom(r *http.Request) *slog.Logger {
	if l, ok := r.Context().Value(loggerKey).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default() // Never return nil
}

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, status int, data envelope) {
	js, err := json.Marshal(data)
	if err != nil {
		http.Error(w, `{"error":{"message":"internal error"}}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, envelope{"error": map[string]string{"message": message}})
}

func (app *application) notFound(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusNotFound, msg)
}

func (app *application) badRequest(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusBadRequest, msg)
}

func (app *application) conflict(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusConflict, msg)
}

func readID(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if id == "" || len(id) > 32 {
		return "", errInvalidID
	}
	for _, c := range id {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '-' {
			return "", errInvalidID
		}
	}
	return id, nil
}

func readString(qs url.Values, key, def string) string {
	if v := qs.Get(key); v != "" {
		return v
	}
	return def
}

func readInt(qs url.Values, key string, defaultValue int) (int, error) {
	v := qs.Get(key)
	if v == "" {
		return defaultValue, nil
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return 0, err
	}
	return i, nil
}

func readBool(qs url.Values, key string) (value, ok bool) {
	v := qs.Get(key)
	if v == "" {
		return false, false
	}
	b, err := strconv.ParseBool(v)
	return b, err == nil
}

func readSort(qs url.Values, allowed []string, def string) (string, bool) {
	v := readString(qs, "sort", def)
	return v, slices.Contains(allowed, v)
}

// package main

// import (
// 	"log/slog"
// 	"net/http"
// 	"os"
// 	"strings"
// 	"time"

// 	"github.com/Sofonias-M/addis-eats-backend.git/internal/menu"
// 	"github.com/Sofonias-M/addis-eats-backend.git/internal/order"
// )

// type config struct {
// 	addr    string
// 	env     string
// 	origins []string
// }

// type application struct {
// 	config config
// 	logger *slog.Logger // Replaced *log.Logger with *slog.Logger [3, 26]
// 	dishes menu.DishReader
// 	orders order.Store
// }

// func main() {
// 	env := os.Getenv("ENV")
// 	if env == "" {
// 		env = "development"
// 	}

// 	addr := os.Getenv("API_ADDR")
// 	if addr == "" {
// 		addr = ":8080"
// 	}

// 	rawOrigins := os.Getenv("CORS_ORIGINS")
// 	if rawOrigins == "" {
// 		rawOrigins = "http://localhost:3000"
// 	}

// 	// Configure slog Handler based on environment [6, 8]
// 	var handler slog.Handler
// 	if env == "development" {
// 		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
// 	} else {
// 		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
// 	}
// 	logger := slog.New(handler)

// 	app := &application{
// 		config: config{
// 			addr:    addr,
// 			env:     env,
// 			origins: strings.Split(rawOrigins, ","),
// 		},
// 		logger: logger,
// 		dishes: menu.NewMemoryStore(),
// 		orders: order.NewMemoryStore(),
// 	}

// 	srv := &http.Server{
// 		Addr:         addr,
// 		Handler:      app.routes(),
// 		ReadTimeout:  5 * time.Second,
// 		WriteTimeout: 10 * time.Second,
// 		IdleTimeout:  time.Minute,
// 	}

// 	// Startup log with structured attributes [28]
// 	logger.Info(
// 		"starting server",
// 		"addr", addr,
// 		"env", env,
// 		"version", "1.0.0",
// 	)

// 	if err := srv.ListenAndServe(); err != nil {
// 		logger.Error("server startup failed", "err", err)
// 		os.Exit(1)
// 	}
// }

// package main

// import (
// 	"crypto/rand"
// 	"encoding/hex"
// 	"encoding/json"
// 	"errors"
// 	"log/slog"
// 	"net/http"
// 	"net/url"
// 	"slices"
// 	"strconv"
// 	"unicode"
// )

// var errInvalidID = errors.New("invalid id format")

// type envelope map[string]any

// // loggerFrom retrieves the request-scoped *slog.Logger from context.
// // Safe fallback: Returns slog.Default() if context is missing a logger, avoiding nil pointer panics
// func loggerFrom(r *http.Request) *slog.Logger {
// 	if l, ok := r.Context().Value(loggerKey).(*slog.Logger); ok && l != nil {
// 		return l
// 	}
// 	return slog.Default() // Never return nil
// }

// func newID() string {
// 	b := make([]byte, 16)
// 	_, _ = rand.Read(b)
// 	return hex.EncodeToString(b)
// }

// func writeJSON(w http.ResponseWriter, status int, data envelope) {
// 	js, err := json.Marshal(data)
// 	if err != nil {
// 		http.Error(w, `{"error":{"message":"internal error"}}`, http.StatusInternalServerError)
// 		return
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)
// 	w.Write(js)
// }

// func writeError(w http.ResponseWriter, status int, message string) {
// 	writeJSON(w, status, envelope{"error": map[string]string{"message": message}})
// }

// func (app *application) notFound(w http.ResponseWriter, msg string) {
// 	writeError(w, http.StatusNotFound, msg)
// }

// func (app *application) badRequest(w http.ResponseWriter, msg string) {
// 	writeError(w, http.StatusBadRequest, msg)
// }

// func (app *application) conflict(w http.ResponseWriter, msg string) {
// 	writeError(w, http.StatusConflict, msg)
// }

// func readID(r *http.Request) (string, error) {
// 	id := r.PathValue("id")
// 	if id == "" || len(id) > 32 {
// 		return "", errInvalidID
// 	}
// 	for _, c := range id {
// 		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '-' {
// 			return "", errInvalidID
// 		}
// 	}
// 	return id, nil
// }

// func readString(qs url.Values, key, def string) string {
// 	if v := qs.Get(key); v != "" {
// 		return v
// 	}
// 	return def
// }

// func readInt(qs url.Values, key string, defaultValue int) (int, error) {
// 	v := qs.Get(key)
// 	if v == "" {
// 		return defaultValue, nil
// 	}
// 	i, err := strconv.Atoi(v)
// 	if err != nil {
// 		return 0, err
// 	}
// 	return i, nil
// }

// func readBool(qs url.Values, key string) (value, ok bool) {
// 	v := qs.Get(key)
// 	if v == "" {
// 		return false, false
// 	}
// 	b, err := strconv.ParseBool(v)
// 	return b, err == nil
// }

// func readSort(qs url.Values, allowed []string, def string) (string, bool) {
// 	v := readString(qs, "sort", def)
// 	return v, slices.Contains(allowed, v)
// }

// package main

// import (
// 	"encoding/json"
// 	"errors"
// 	"net/http"
// 	"net/url"
// 	"slices"
// 	"strconv"
// 	"unicode"
// )

// var errInvalidID = errors.New("invalid id format")

// // envelope wraps all JSON outputs into a standardized top-level map [11].
// type envelope map[string]any

// // writeJSON standardizes Content-Type headers and JSON encoding across all endpoints.
// func writeJSON(w http.ResponseWriter, status int, data envelope) {
// 	js, err := json.Marshal(data)
// 	if err != nil {
// 		http.Error(w, `{"error":{"message":"internal error"}}`, http.StatusInternalServerError)
// 		return
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)
// 	w.Write(js)
// }

// func writeError(w http.ResponseWriter, status int, message string) {
// 	writeJSON(w, status, envelope{"error": map[string]string{"message": message}})
// }

// func (app *application) serverError(w http.ResponseWriter, err error) {
// 	app.logger.Println("SERVER ERROR:", err)
// 	writeError(w, http.StatusInternalServerError, "internal error")
// }

// func (app *application) notFound(w http.ResponseWriter, msg string) {
// 	writeError(w, http.StatusNotFound, msg)
// }

// func (app *application) badRequest(w http.ResponseWriter, msg string) {
// 	writeError(w, http.StatusBadRequest, msg)
// }

// // conflict returns HTTP 409 Conflict when a request is valid but contradicts domain state [7, 8].
// func (app *application) conflict(w http.ResponseWriter, msg string) {
// 	writeError(w, http.StatusConflict, msg)
// }

// // readID validates path parameters (alphanumeric + hyphen, <= 32 chars).
// func readID(r *http.Request) (string, error) {
// 	id := r.PathValue("id")
// 	if id == "" || len(id) > 32 {
// 		return "", errInvalidID
// 	}
// 	for _, c := range id {
// 		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '-' {
// 			return "", errInvalidID
// 		}
// 	}
// 	return id, nil
// }

// func readString(qs url.Values, key, def string) string {
// 	if v := qs.Get(key); v != "" {
// 		return v
// 	}
// 	return def
// }

// func readInt(qs url.Values, key string, defaultValue int) (int, error) {
// 	v := qs.Get(key)
// 	if v == "" {
// 		return defaultValue, nil
// 	}
// 	i, err := strconv.Atoi(v)
// 	if err != nil {
// 		return 0, err
// 	}
// 	return i, nil
// }

// func readBool(qs url.Values, key string) (value, ok bool) {
// 	v := qs.Get(key)
// 	if v == "" {
// 		return false, false
// 	}
// 	b, err := strconv.ParseBool(v)
// 	return b, err == nil
// }

// func readSort(qs url.Values, allowed []string, def string) (string, bool) {
// 	v := readString(qs, "sort", def)
// 	return v, slices.Contains(allowed, v)
// }

// package main

// import (
// 	"encoding/json"
// 	"net/http"
// )

// // envelope standardizes the top-level response container across all endpoints.
// type envelope map[string]any

// func writeJSON(w http.ResponseWriter, status int, data envelope) {
// 	js, err := json.Marshal(data)
// 	if err != nil {
// 		http.Error(w, `{"error":{"message":"internal error"}}`, http.StatusInternalServerError)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)
// 	w.Write(js)
// }

// func writeError(w http.ResponseWriter, status int, message string) {
// 	writeJSON(w, status, envelope{"error": map[string]string{"message": message}})
// }

// // serverError logs the detailed error and outputs a 500 response.
// // IT IS THE ONLY FUNCTION IN THE CODEBASE AUTHORIZED TO WRITE StatusInternalServerError.
// func (app *application) serverError(w http.ResponseWriter, err error) {
// 	app.logger.Println("SERVER ERROR:", err)
// 	writeError(w, http.StatusInternalServerError, "internal error")
// }

// func (app *application) notFound(w http.ResponseWriter, msg string) {
// 	writeError(w, http.StatusNotFound, msg)
// }

// func (app *application) badRequest(w http.ResponseWriter, msg string) {
// 	writeError(w, http.StatusBadRequest, msg)
// }

// // writeJSON handles header ordering: 1. Header, 2. WriteHeader, 3. Write
// // func writeJSON(w http.ResponseWriter, status int, data any) {
// // 	b, err := json.Marshal(data)
// // 	if err != nil {
// // 		http.Error(w, "encoding failure", http.StatusInternalServerError)
// // 		return
// // 	}
// // 	w.Header().Set("Content-Type", "application/json")
// // 	w.WriteHeader(status)
// // 	w.Write(b)
// // }

// // // writeError outputs a standardized error JSON envelope
// // func writeError(w http.ResponseWriter, status int, msg string) {
// // 	writeJSON(w, status, map[string]string{"error": msg})
// // }
