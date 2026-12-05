package main

import (
	"net/http"

	_ "github.com/Sofonias-M/addis-eats-backend.git/docs"
	httpSwagger "github.com/swaggo/http-swagger"
	// _ "github.com/IBT-MERN-STACK/addis-eats-backend/docs" // Blank import registers generated docs
	// httpSwagger "github.com/swaggo/http-swagger"
)

// @title			Addis Eats API
// @version		1.0
// @description	Food delivery API for Addis Ababa.
// @host			localhost:8080
// @BasePath		/
type middleware func(http.Handler) http.Handler

func chain(h http.Handler, m ...middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// Swagger UI Route [8, 23, 24]
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	mux.HandleFunc("GET /v1/health", app.health)
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)
	// mux.HandleFunc("POST /v1/orders", app.createOrder)
	// mux.HandleFunc("GET /v1/orders/{id}", app.showOrder)
	// mux.HandleFunc("PATCH /v1/orders/{id}", app.patchOrder)

	//Protected Routes
	mux.Handle("POST /v1/orders", app.requireAuth(http.HandlerFunc(app.createOrder)))
	mux.Handle("GET /v1/orders/{id}", app.requireAuth(http.HandlerFunc(app.showOrder)))
	mux.Handle("PATCH /v1/orders/{id}", app.requireAuth(http.HandlerFunc(app.patchOrder)))

	mux.HandleFunc("/", app.notFoundRoute)

	return chain(
		mux,
		app.recoverPanic,
		app.requestID,
		app.logRequest,
		app.secureHeaders,
		app.enableCORS,
	)
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "the requested resource was not found")
}

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]string{
			"status":      "available",
			"environment": "development",
			"version":     "v1",
		},
	})
}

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
