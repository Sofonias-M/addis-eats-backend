package main

import (
	"net/http"

	_ "github.com/Sofonias-M/addis-eats-backend.git/docs"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/user"

	// _ "github.com/IBT-MERN-STACK/addis-eats-backend/docs" // Blank import registers generated docs
	// _ "github.com/IBT-MERN-STACK/addis-eats-backend/docs"
	// "github.com/IBT-MERN-STACK/addis-eats-backend/internal/user"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title			Addis Eats API
// @version		1.0
// @description	Food delivery API for Addis Ababa.
// @host			localhost:8080
// @BasePath		/
// @title Addis Eats API
// @version 1.0
// @description Production food delivery REST API for Addis Ababa built with Go.
// @contact.name Addis Eats Engineering Team
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey bearerAuth
// @in header
// @name Authorization
// @description Enter 'Bearer ' followed by your signed JWT access token.

type middleware func(http.Handler) http.Handler

// chain applies middleware functions sequentially from outer to inner.
func chain(h http.Handler, m ...middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

// routes constructs the main HTTP handler tree, registering endpoints and security wrappers.
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// Swagger UI Route [8, 23, 24]
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)
	// Helper closure: Protects route with mandatory JWT authentication
	authed := func(h http.HandlerFunc) http.Handler {
		return app.requireAuth(http.HandlerFunc(h))
	}

	// Helper closure: Protects route with mandatory JWT authentication AND role-based allow-lists
	role := func(h http.HandlerFunc, rs ...user.Role) http.Handler {
		return app.requireAuth(app.requireRole(rs...)(http.HandlerFunc(h)))
	}

	// -------------------------------------------------------------------------
	// 1. System, Documentation, & Operational Metrics Endpoints
	// -------------------------------------------------------------------------
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("GET /v1/health", app.health)
	mux.HandleFunc("GET /v1/metrics", app.metrics)

	// Auth routes
	// -------------------------------------------------------------------------
	// 2. Authentication Endpoints (Public)
	// -------------------------------------------------------------------------
	mux.HandleFunc("POST /v1/auth/login", app.login)
	mux.HandleFunc("POST /v1/auth/refresh", app.refresh)

	// -------------------------------------------------------------------------
	// 3. Menu / Dishes Endpoints
	// -------------------------------------------------------------------------
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

	// Public GET route for serving dish images
	mux.HandleFunc("GET /v1/dishes/{id}/image", app.showDishImage)

	// Protected POST route for uploading dish images (Requires JWT + Restaurant Role)
	mux.Handle("POST /v1/dishes/{id}/image", role(app.uploadDishImage, user.RoleRestaurant))

	//Protected Routes
	mux.Handle("POST /v1/orders", app.requireAuth(http.HandlerFunc(app.createOrder)))
	mux.Handle("GET /v1/orders/{id}", app.requireAuth(http.HandlerFunc(app.showOrder)))
	mux.Handle("PATCH /v1/orders/{id}", app.requireAuth(http.HandlerFunc(app.patchOrder)))
	// -------------------------------------------------------------------------
	// 4. Order Endpoints (Protected by Authentication & RBAC)
	// -------------------------------------------------------------------------
	// Only customers can place new orders
	mux.Handle("POST /v1/orders", role(app.createOrder, user.RoleCustomer))

	// Any authenticated user can access list/show/patch, but internal logic enforces BOLA ownership
	mux.Handle("GET /v1/orders", authed(app.listOrders))
	mux.Handle("GET /v1/orders/{id}", authed(app.showOrder))
	mux.Handle("PATCH /v1/orders/{id}", authed(app.patchOrder))

	// -------------------------------------------------------------------------
	// 5. Real-Time Streaming Endpoints
	// -------------------------------------------------------------------------
	mux.Handle("POST /v1/stream/ticket", authed(app.createStreamTicket))
	mux.HandleFunc("GET /v1/orders/{id}/stream", app.streamOrderStatus)

	// Fallback route for unmatched URL patterns
	mux.HandleFunc("/", app.notFoundRoute)

	// Global Middleware Pipeline Execution Order:
	// recoverPanic -> requestID -> logRequest -> secureHeaders -> enableCORS -> rateLimit -> Router
	return chain(
		mux,
		app.recoverPanic,
		app.requestID,
		app.logRequest,
		app.secureHeaders,
		app.enableCORS,
		app.rateLimit,
	)
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "the requested resource was not found")
}

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]string{
			"status":      "available",
			"environment": app.config.env,
			"version":     "v1",
		},
	})
}


func (app *application) metrics(w http.ResponseWriter, r *http.Request) {
	openConns, droppedTotal := app.hub.Metrics()
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]any{
			"open_connections": openConns,
			"dropped_clients":  droppedTotal,
		},
	})
}

// package main

// import (
// 	"net/http"

// 	_ "github.com/Sofonias-M/addis-eats-backend.git/docs"
// 	httpSwagger "github.com/swaggo/http-swagger"
// 	// _ "github.com/IBT-MERN-STACK/addis-eats-backend/docs" // Blank import registers generated docs
// 	// httpSwagger "github.com/swaggo/http-swagger"
// )

// // @title			Addis Eats API
// // @version		1.0
// // @description	Food delivery API for Addis Ababa.
// // @host			localhost:8080
// // @BasePath		/
// type middleware func(http.Handler) http.Handler

// func chain(h http.Handler, m ...middleware) http.Handler {
// 	for i := len(m) - 1; i >= 0; i-- {
// 		h = m[i](h)
// 	}
// 	return h
// }

// func (app *application) routes() http.Handler {
// 	mux := http.NewServeMux()

// 	// Swagger UI Route [8, 23, 24]
// 	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

// 	mux.HandleFunc("GET /v1/health", app.health)
// 	mux.HandleFunc("GET /v1/dishes", app.listDishes)
// 	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)
// 	// mux.HandleFunc("POST /v1/orders", app.createOrder)
// 	// mux.HandleFunc("GET /v1/orders/{id}", app.showOrder)
// 	// mux.HandleFunc("PATCH /v1/orders/{id}", app.patchOrder)

// 	//Protected Routes
// 	mux.Handle("POST /v1/orders", app.requireAuth(http.HandlerFunc(app.createOrder)))
// 	mux.Handle("GET /v1/orders/{id}", app.requireAuth(http.HandlerFunc(app.showOrder)))
// 	mux.Handle("PATCH /v1/orders/{id}", app.requireAuth(http.HandlerFunc(app.patchOrder)))

// 	mux.HandleFunc("/", app.notFoundRoute)

// 	return chain(
// 		mux,
// 		app.recoverPanic,
// 		app.requestID,
// 		app.logRequest,
// 		app.secureHeaders,
// 		app.enableCORS,
// 	)
// }

// func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
// 	app.notFound(w, "the requested resource was not found")
// }

// func (app *application) health(w http.ResponseWriter, r *http.Request) {
// 	writeJSON(w, http.StatusOK, envelope{
// 		"data": map[string]string{
// 			"status":      "available",
// 			"environment": "development",
// 			"version":     "v1",
// 		},
// 	})
// }

// package main

// import (
// 	"net/http"

// 	_ "github.com/Sofonias-M/addis-eats-backend.git/docs"
// 	httpSwagger "github.com/swaggo/http-swagger"
// )

// type middleware func(http.Handler) http.Handler

// // chain applies middleware functions in reverse so the first element runs outermost [7, 23].
// func chain(h http.Handler, m ...middleware) http.Handler {
// 	for i := len(m) - 1; i >= 0; i-- {
// 		h = m[i](h)
// 	}
// 	return h
// }

// // routes defines the application's central routing table.
// // TEACHING NOTE (REST Naming):
// // 1. Plural Nouns: Endpoints use `/v1/dishes` instead of `/v1/menu` or `/v1/createOrder` [13, 14].
// // 2. Explicit Version Prefix: `/v1` guarantees backward compatibility as APIs evolve [15, 16].
// // 3. Catch-All Route: Catch-all `"/"` guarantees unmapped URLs answer with JSON error envelopes.
// func (app *application) routes() http.Handler {
// 	mux := http.NewServeMux()

// 	// System Endpoints
// 	mux.HandleFunc("GET /v1/health", app.health)

// 	// Dishes Collection & Resource Endpoints
// 	mux.HandleFunc("GET /v1/dishes", app.listDishes)
// 	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

// 	// Orders Collection & Resource Endpoints
// 	mux.HandleFunc("POST /v1/orders", app.createOrder)
// 	mux.HandleFunc("GET /v1/orders/{id}", app.showOrder)
// 	mux.HandleFunc("PATCH /v1/orders/{id}", app.patchOrder)

// 	// Catch-all Unmatched Route
// 	mux.HandleFunc("/", app.notFoundRoute)

// 	// @title Addis Eats API
// 	// @version 1.0
// 	// @description Food delivery API for Addis Ababa.
// 	// @host localhost:8080
// 	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

// 	// return mux

// 	return chain(
// 		mux,
// 		app.recoverPanic,
// 		app.requestID,
// 		app.logRequest,
// 		app.secureHeaders,
// 		app.enableCORS,
// 	)

// }

// func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
// 	app.notFound(w, "the requested resource was not found")
// }

// func (app *application) health(w http.ResponseWriter, r *http.Request) {
// 	writeJSON(w, http.StatusOK, envelope{
// 		"data": map[string]string{
// 			"status":      "available",
// 			"environment": "development",
// 			"version":     "v1",
// 		},
// 	})
// }

// package main

// import (
// 	"net/http"
// )

// func (app *application) routes() http.Handler {

// 	mux := http.NewServeMux()

// 	mux.HandleFunc("GET /health", app.health)
// 	mux.HandleFunc("GET /menu", app.listDishes)
// 	mux.HandleFunc("GET /menu/{id}", app.showDish)
// 	// mux.HandleFunc("GET /orders/{id}", app.showOrder)
// 	mux.HandleFunc("POST /orders", app.createOrder)
// 	return mux

// 	// mux.HandleFunc("GET /health", app.health)
// 	// mux.HandleFunc("GET /menu", app.listDishes)
// 	// mux.HandleFunc("GET /menu/{id}", app.showDish)
// 	// mux.HandleFunc("GET /orders/{id}", app.cancelOrder)
// 	// mux.HandleFunc("POST /orders", app.createOrder)
// 	// mux.HandleFunc("DELETE /orders/{id}", app.cancelOrder)

// 	// return mux
// }
