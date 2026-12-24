package main

import (
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/Sofonias-M/addis-eats-backend.git/internal/menu"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/order"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/validator"
)

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	// Log full detail to stdout at Error level with stack trace [16, 17]
	loggerFrom(r).Error(
		"server error",
		"err", err.Error(),
		"method", r.Method,
		"path", r.URL.Path,
		"trace", string(debug.Stack()), // Stack trace attached ONLY at Error level [16, 17]
	)
	writeJSON(w, http.StatusInternalServerError, envelope{
		"error": map[string]any{
			"message":    "internal error",
			"request_id": requestIDFrom(r),
		},
	})
}

func (app *application) failedValidation(w http.ResponseWriter, r *http.Request, fields map[string]string) {
	// Client 4xx validation failures are logged at Info/Debug level, NOT Error [7, 18]
	loggerFrom(r).Info("validation failed", "fields", fields)
	writeJSON(w, http.StatusUnprocessableEntity, envelope{
		"error": map[string]any{
			"message":    "the request was not valid",
			"fields":     fields,
			"request_id": requestIDFrom(r),
		},
	})
}

func (app *application) handleError(w http.ResponseWriter, r *http.Request, err error) {
	var vErr *validator.Error
	switch {
	case errors.As(err, &vErr):
		app.failedValidation(w, r, vErr.Fields)
	case errors.Is(err, menu.ErrNotFound), errors.Is(err, order.ErrNotFound):
		loggerFrom(r).Info("resource not found", "path", r.URL.Path)
		writeJSON(w, http.StatusNotFound, envelope{
			"error": map[string]any{
				"message":    "resource not found",
				"request_id": requestIDFrom(r),
			},
		})
	case errors.Is(err, order.ErrIllegalTransition):
		loggerFrom(r).Info("illegal state transition", "err", err.Error())
		writeJSON(w, http.StatusConflict, envelope{
			"error": map[string]any{
				"message":    err.Error(),
				"request_id": requestIDFrom(r),
			},
		})
	default:
		app.serverError(w, r, err)
	}
}

func (app *application) invalidCredentials(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusUnauthorized, envelope{
		"error": map[string]any{
			"message":    "invalid credentials",
			"request_id": requestIDFrom(r),
		},
	})
}

func (app *application) invalidToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="addis-eats-api"`)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusUnauthorized, envelope{
		"error": map[string]any{
			"message":    "invalid or missing authentication token",
			"request_id": requestIDFrom(r),
		},
	})
}

func (app *application) forbidden(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusForbidden, envelope{
		"error": map[string]any{
			"message":    "forbidden",
			"request_id": requestIDFrom(r),
		},
	})
}

func (app *application) rateLimitExceeded(w http.ResponseWriter, r *http.Request, retryAfterSec int) {
	w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfterSec))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Rate-Limit", "2")
	w.Header().Set("X-Rate-Limit-Remaining", "0")
	w.Header().Set("X-Rate-Limit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Second*600).Unix()))
	writeJSON(w, http.StatusTooManyRequests, envelope{
		"error": map[string]any{
			"message":    "rate limit exceeded, please try again later",
			"request_id": requestIDFrom(r),
		},
	})
}

// package main

// import (
// 	"errors"
// 	"net/http"

// 	"github.com/Sofonias-M/addis-eats-backend.git/internal/menu"
// 	"github.com/Sofonias-M/addis-eats-backend.git/internal/order"
// 	"github.com/Sofonias-M/addis-eats-backend.git/internal/validator"
// 	// "github.com/IBT-MERN-STACK/addis-eats-backend/internal/menu"
// 	// "github.com/IBT-MERN-STACK/addis-eats-backend/internal/order"
// 	// "github.com/IBT-MERN-STACK/addis-eats-backend/internal/validator"
// )

// // failedValidation formats field-level validation failures into a 422 JSON envelope [3].
// func (app *application) failedValidation(w http.ResponseWriter, fields map[string]string) {
// 	writeJSON(w, http.StatusUnprocessableEntity, envelope{
// 		"error": map[string]any{
// 			"message": "the request was not valid",
// 			"fields":  fields,
// 		},
// 	})
// }

// // handleError acts as the single exit door for handler errors.
// // It maps internal domain errors to appropriate HTTP status codes [10, 11].
// func (app *application) handleError(w http.ResponseWriter, err error) {
// 	var vErr *validator.Error
// 	switch {
// 	case errors.As(err, &vErr):
// 		// 422 Unprocessable Entity for validation failures [10]
// 		app.failedValidation(w, vErr.Fields)
// 	case errors.Is(err, menu.ErrNotFound), errors.Is(err, order.ErrNotFound):
// 		// 404 Not Found for missing resources [10]
// 		app.notFound(w, "resource not found")
// 	case errors.Is(err, order.ErrIllegalTransition):
// 		// 409 Conflict for invalid state machine steps [10]
// 		app.conflict(w, err.Error())
// 	default:
// 		// 500 Internal Server Error for unmapped server bugs (logged in full) [10, 22]
// 		app.serverError(w, err)
// 	}
// }
