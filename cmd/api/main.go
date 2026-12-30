package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Sofonias-M/addis-eats-backend.git/internal/auth"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/menu"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/order"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/user"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/storage"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/notify"
)

type config struct {
	add	string
	origins []string
	env     string
	uploadDir string
	smtpHost  string
	smtpPort  int
	smtpUser  string
	smtpPass  string
	smtpFrom  string
}

type application struct {
	config  config
	logger  *log.Logger
	dishes  menu.DishReader
	orders  order.Store
	users   user.Store
	tokens  *auth.TokenService
	limiter *rateLimiter
	files storage.Store
	config   config
	logger   *slog.Logger // Replaced *log.Logger with *slog.Logger [3, 26]
	dishes   menu.DishReader
	orders   order.Store
	users    user.Store
	tokens   *auth.TokenService
	limiter  *rateLimiter
	files    storage.Store
	notifier notify.Notifier
	wg       sync.WaitGroup // Tracks background goroutines during graceful shutdown
}

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	// Load allowed CORS origins from environment variable (default to dev frontend) [16]
	rawOrigins := os.Getenv("CORS_ORIGINS")
	if rawOrigins == "" {
		rawOrigins = "http://localhost:3000"
	}
	origins := strings.Split(rawOrigins, ",")

	environment := os.Getenv("ENV")
	if environment == "" {
		environment = "development"
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		logger.Fatal("JWT_SECRET must be set")
	}

	// Environment configuration for upload storage directory
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	smtpHost := os.Getenv("SMTP_HOST")
	if smtpHost == "" {
		smtpHost = "localhost"
	}

	smtpPortStr := os.Getenv("SMTP_PORT")
	smtpPort, _ := strconv.Atoi(smtpPortStr)
	if smtpPort == 0 {
		smtpPort = 1025 // Default MailHog SMTP port
	}

	smtpFrom := os.Getenv("SMTP_SENDER")
	if smtpFrom == "" {
		smtpFrom = "no-reply@addiseats.et"
	}

	// Configure slog Handler based on environment [6, 8]
	var handler slog.Handler
	if env == "development" {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	logger := slog.New(handler)

	// Initialize Notification provider
	var notifier notify.Notifier
	smtpNotifier, err := notify.NewSMTPNotifier(smtpHost, smtpPort, os.Getenv("SMTP_USER"), os.Getenv("SMTP_PASS"), smtpFrom, logger)
	if err != nil {
		logger.Warn("failed to initialize SMTP notifier, falling back to LogNotifier", "err", err)
		notifier = notify.NewLogNotifier(logger)
	} else {
		notifier = smtpNotifier
	}

	// Inject dependencies into application struct
	app := &application{
		config:  config{
			addr: addr, 
			origins: strings.Split(rawOrigins, ","), 
			env: environment,
			uploadDir: uploadDir,
			smtpHost:  smtpHost,
			smtpPort:  smtpPort,
			smtpFrom:  smtpFrom,
		},
		logger:  logger,
		dishes:  menu.NewMemoryStore(),
		orders:  order.NewMemoryStore(),
		users:   user.NewMemoryStore(),
		tokens:  auth.NewTokenService(secret),
		limiter: newRateLimiter(),
		files:   storage.NewLocalStore(uploadDir), // Instantiate local storage provider
	}

	// Configure server with explicit connection timeouts to prevent slowloris attacks
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger.Printf("starting server on %s", srv.Addr)
	logger.Fatal(srv.ListenAndServe())
	"upload_dir", uploadDir,

// Listen for termination signals for graceful shutdown
	shutdownError := make(chan error, 1)

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit

		logger.Info("shutting down server", "signal", s.String())

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			shutdownError <- err
			return
		}

		// Wait for in-flight background goroutines to finish
		logger.Info("completing background tasks...")
		app.wg.Wait()
		shutdownError <- nil
	}()

	logger.Info(
		"starting server",
@@ -104,4 +172,12 @@
		logger.Error("server startup failed", "err", err)
		os.Exit(1)
	}

	err = <-shutdownError
	if err != nil {
		logger.Error("server shutdown failed", "err", err)
		os.Exit(1)
	}

	logger.Info("server stopped gracefully")

}
// package main

// import (
// 	"log"
// 	"net/http"
// 	"os"
// 	"time"

// 	"github.com/Sofonias-M/addis-eats-backend.git/internal/menu"
// 	"github.com/Sofonias-M/addis-eats-backend.git/internal/order"
// 	// "github.com/eyasu-teshome/addis-eats-api/internal/menu"
// )

// type application struct {
// 	logger *log.Logger
// 	dishes menu.DishReader
// 	orders order.Store
// }

// func main() {
// 	logger := log.New(os.Stdout, "", log.LstdFlags)

// 	app := &application{
// 		logger: logger,
// 		dishes: menu.NewMemoryStore(),
// 		orders: order.NewMemoryStore(),
// 	}

// 	srv := &http.Server{
// 		Addr:         ":8080",
// 		Handler:      app.routes(),
// 		ReadTimeout:  5 * time.Second,
// 		WriteTimeout: 10 * time.Second,
// 		IdleTimeout:  time.Minute,
// 	}

// 	logger.Printf("starting server on %s", srv.Addr)
// 	logger.Fatal(srv.ListenAndServe())

// }

// // type Area interface {
// // 	Area() float64
// // }

// // type Rectangle struct {
// // 	Length, Width float64
// // }

// // func (r Rectangle) Area() float64 {
// // 	return r.Length * r.Width
// // }

// // type Circle struct {
// // 	Radius float64
// // }

// // func (c Circle) Area() float64 {
// // 	return 3.14159 * c.Radius * c.Radius
// // }

// // func printArea(a Area) {
// // 	fmt.Println("Area:", a.Area())
// // }

// // type Demand interface {
// // 	log.Println("Request recieved on port :8080")
// // }

// // type Handler interface {
// // 	ServeHTTP(w http.ResponseWriter, r *http.Request)
// // }

// // type application struct {
// // 	logger *log.Logger
// // 	dishes menu.DishReader
// // 	orders order.OrderReader
// // }

// // // 1. a plain function
// // // func health(w http.ResponseWriter, r *http.Request) {
// // // 	w.Write([]byte("ok\n"))
// // // 	w.Write([]byte("The server is responding correctly!\n"))
// // // 	log.Printf("Handled %s request fot %s\n", r.Method, r.URL.Path)
// // // 	fmt.Fprintf(w, "Handled %s request fot %s\n", r.Method, r.URL.Path)
// // // 	// w.Write([]byte("log.Println("Requested again.")")
// // // }

// // func main() {
// // 	// fmt.Println("Addis Eats API - Bole kitchen online")

// // 	// rectangle := Rectangle{
// // 	// 	Length: 10,
// // 	// 	Width:  5,
// // 	// }

// // 	// circle := Circle{
// // 	// 	Radius: 5,
// // 	// }

// // 	// printArea(rectangle)
// // 	// printArea(circle)

// // 	// mux := http.NewServeMux()
// // 	// mux.HandleFunc("GET /health", health)
// // 	// mux.HandleFunc("GET /")
// // 	// log.Println("listening on :8080")
// // 	// log.Fatal(http.ListenAndServe(":8080", mux))

// // 	logger := log.New(os.Stdout, "", log.LstdFlags)
// // 	store := menu.NewMemoryStore()
// // 	storeOrder := order.OrderNewMemoryStore()
// // 	app := &application{
// // 		logger: logger,
// // 		dishes: store, // Satisfies DishReader interface implicitly
// // 		orders: storeOrder,
// // 	}

// // 	addr := os.Getenv("API_ADDR")
// // 	if addr == "" {
// // 		addr = ":8080"
// // 	}

// // 	srv := &http.Server{
// // 		Addr:         addr,
// // 		Handler:      app.routes(),
// // 		ReadTimeout:  5 * time.Second,
// // 		WriteTimeout: 10 * time.Second,
// // 		IdleTimeout:  time.Minute,
// // 	}

// // 	logger.Printf("starting server on %s", addr)
// // 	logger.Fatal(srv.ListenAndServe())

// // 	// var restaurant string = "Yod Abyssinia" // explicit
// // 	// var area = "Bole"                       // inferred
// // 	// var priceSantim int                     // zero value: 0

// // 	// courier := "Dawit Tesfaye"   // short form
// // 	// orders, revenue := 12, 84500 // multiple

// // 	// var ( // grouped
// // 	// 	city     = "Addis Ababa"
// // 	// 	currency = "ETB"
// // 	// )

// // 	// feeSantim := 3000 // Bole: 30.00 ETB

// // 	// if area == "Megenagna" {
// // 	// 	feeSantim := 4500      // NEW variable, inner scope
// // 	// 	fmt.Println(feeSantim) // 4500
// // 	// }

// // 	// fmt.Println(feeSantim) // still 3000  <-- the bug

// // 	// // fix: assign, do not redeclare
// // 	// if area == "Megenagna" {
// // 	// 	feeSantim = 4500
// // 	// }

// // 	// var subtotalSantim int = 68500   // 685.00 ETB
// // 	// var ratePct float64 = 5

// // 	// // service := subtotalSantim * ratePct  // does NOT compile

// // 	// service := int(float64(subtotalSantim) * ratePct / 100)
// // 	// total := subtotalSantim + service

// // 	// fmt.Println(total)               // 71925 santim

// // 	// var small int32 = 900
// // 	// var big int64 = int64(small)     // widening is still explicit

// // 	// dish := "ዶሮ ወጥ"           // Doro Wat in Amharic

// // 	// fmt.Println(len(dish))              // 19  <- bytes
// // 	// fmt.Println(len([]rune(dish)))      // 7   <- characters

// // 	// for i, r := range dish {            // range decodes UTF-8
// // 	// 	fmt.Printf("%d %c\n", i, r)
// // 	// }

// // 	// name := "Yod Abyssinia"
// // 	// fmt.Println(strings.ToUpper(name))
// // 	// fmt.Println(strings.HasPrefix("0911223344", "09"))

// // 	// import "strconv"

// // 	// qty, err := strconv.Atoi("3")      // string -> int
// // 	// if err != nil {                    // taught fully on D53
// // 	// 	// "3x" would land here
// // 	// }

// // 	// text := strconv.Itoa(68500)        // int -> string

// // 	// rating, err := strconv.ParseFloat("4.6", 64)
// // 	// paid, err := strconv.ParseBool("true")

// // 	// if subtotalSantim >= 50000 {
// // 	// feeSantim = 0            // free over 500 ETB
// // 	// } else if area == "Bole" {
// // 	// 	feeSantim = 3000
// // 	// } else {
// // 	// 	feeSantim = 4500
// // 	// }

// // 	// // init statement: scope the value to the if
// // 	// if qty, err := strconv.Atoi(input); err == nil && qty > 0 {
// // 	// 	order.Quantity = qty
// // 	// }
// // 	// // qty and err do not exist here

// // 	// prices := []int{18500, 24000, 12000}   // santim

// // 	// for i, p := range prices {
// // 	// 	fmt.Printf("%d: %.2f ETB\n", i, float64(p)/100)
// // 	// }

// // 	// fees := map[string]int{"Bole": 3000, "Piassa": 4000}
// // 	// for area, fee := range fees {          // ORDER IS RANDOM
// // 	// 	fmt.Println(area, fee)
// // 	// }

// // 	// for _, p := range prices {             // index discarded
// // 	// 	subtotal += p
// // 	// }

// // }
