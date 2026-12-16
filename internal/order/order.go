package order

import (
	"errors"
	"time"

	"github.com/Sofonias-M/addis-eats-backend.git/internal/delivery"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/menu"
)

var (
	ErrEmptyOrder = errors.New("order must contain at least one item")
	ErrNotFound   = errors.New("order not found")
)

// Order represents an active food delivery order.
type Order struct {
	ID          string      `json:"id"`
	Area        string      `json:"area"`
	Phone       string      `json:"phone"`
	Items       []menu.Dish `json:"items"`
	Status      Status      `json:"status"`       // Custom enum type with custom JSON marshaling
	TotalSantim int         `json:"total_santim"` // Money remains integer santim across calculation and output
	PlacedAt    time.Time   `json:"placed_at"`
	UserID      string      `json:"user_id,omitempty"`
	CourierID   string      `json:"courier_id,omitempty"`
}

func New(area, phone string, items []menu.Dish) Order {
	return Order{
		Area:   area,
		Phone:  phone,
		Items:  items,
		Status: StatusPlaced,
	}
}

// ComputeTotal calculates pricing, 5% service fees, and delivery fees.
// TEACHING NOTE: Pricing logic is calculated on the server using validated dish data.
// Clients must never supply item prices or totals in request payloads.
func (o *Order) ComputeTotal() (int, error) {
	if len(o.Items) == 0 {
		return 0, ErrEmptyOrder
	}

	subtotal := 0
	for _, item := range o.Items {
		subtotal += item.PriceSantim
	}

	serviceFee := int(float64(subtotal) * 0.05)

	deliveryFee := 0
	if subtotal < 50000 { // Free delivery for subtotals >= 50,000 santim (500 ETB)
		fee, err := delivery.FeeSantim(o.Area)
		if err != nil {
			return 0, err
		}
		deliveryFee = fee
	}

	o.TotalSantim = subtotal + serviceFee + deliveryFee
	return o.TotalSantim, nil
}

// package main
// package order

// // import "fmt"
// import (
// 	"errors"
// 	"time"

// 	"github.com/Sofonias-M/addis-eats-backend.git/internal/delivery"
// 	"github.com/Sofonias-M/addis-eats-backend.git/internal/menu"
// )

// var ErrEmptyOrder = errors.New("order must contain at least one item")

// type Order struct {
// 	ID          string      `json:"id"`
// 	Area        string      `json:"area"`
// 	Phone       string      `json:"phone"`
// 	Items       []menu.Dish `json:"items"`
// 	Status      string      `json:"status"`
// 	TotalSantim int         `json:"total_santim"`
// 	PlacedAt    time.Time   `json:"placed_at"`
// }

// func New(area, phone string, items []menu.Dish) Order {
// 	return Order{
// 		Area:   area,
// 		Phone:  phone,
// 		Items:  items,
// 		Status: "placed",
// 	}
// }

// // ComputeTotal calculates pricing rules and populates the TotalSantim struct field.
// func (o *Order) ComputeTotal() (int, error) {
// 	if len(o.Items) == 0 {
// 		return 0, ErrEmptyOrder
// 	}

// 	subtotal := 0
// 	for _, item := range o.Items {
// 		subtotal += item.PriceSantim
// 	}

// 	serviceFee := int(float64(subtotal) * 0.05)

// 	deliveryFee := 0
// 	if subtotal < 50000 { // Free delivery for orders >= 50,000 santim (500 ETB)
// 		fee, err := delivery.FeeSantim(o.Area)
// 		if err != nil {
// 			return 0, err
// 		}
// 		deliveryFee = fee
// 	}

// 	o.TotalSantim = subtotal + serviceFee + deliveryFee
// 	return o.TotalSantim, nil
// }

// var ErrNotFound = errors.New("order not found")

// // Dish represents a menu item with snake_case JSON tags
// type Order struct {
// 	ID          string `json:"id"`
// 	Name        string `json:"name"`
// 	PriceSantim int    `json:"price_santim"` // Kept as integer to avoid floating-point errors
// 	IsFasting   bool   `json:"is_fasting"`
// 	Note        string `json:"note,omitempty"` // Omitted if empty
// }

// // OrderReader defines read capabilities for menu items
// type OrderReader interface {
// 	All() ([]Order, error)
// 	ByID(id string) (Order, error)
// }

// func serviceFeeSantim(subtotal int) int {
// 	return int(float64(subtotal) * 0.05)
// }

// // shared type: written once, not twice
// func lineTotal(priceSantim, qty int) int {
// 	return priceSantim * qty
// }

// // // exported: capital letter, visible outside the package
// func TotalSantim(subtotal, fee, delivery int) int {
// 	return subtotal + fee + delivery
// }

// func deliveryFeeSantim(area string) (int, error) {
// 	switch area {
// 	case "Bole":
// 		return 3000, nil
// 	case "Kazanchis":
// 		return 3500, nil
// 	}
// 	return 0, fmt.Errorf("unserved area %q", area)
// }

// fee, err := deliveryFeeSantim("Ayat")
// if err != nil {
// 	// handle it here, immediately

// type Dish struct {
//     Name        string
//     PriceSantim int
//     IsFasting   bool
// }

// field names: clear, and safe to reorder
// d := Dish{Name: "Shiro", PriceSantim: 12000, IsFasting: true}

// var empty Dish             // {"" 0 false}
// fmt.Println(d.Name, d.PriceSantim)

// shiro := Dish {
// 	Name: "shiro"
// 	PriceSantim: 300
// 	IsFasting: true
// }

// type Order struct {
//     Items []Dish
//     Area  string
//     Paid  bool
// }

// order1 := Order {
// 	Items: []Dish {shiro}
// 	Area: "Bole"
// 	Paid: false
// }

// func (o Order) SubtotalSantim() int {
//     total := 0
//     for _, d := range o.Items { total += d.PriceSantim }
//     return total
// }

// // pointer receiver: modifies the order
// func (o *Order) AddItem(d Dish) {
//     o.Items = append(o.Items, d)
// }

// order.AddItem(shiro)          // Go takes the address for you
// fmt.Println(order.SubtotalSantim())

// func main() {
// 	fmt.Println("Trial and Error")

// 	// 	func taxCalculator(priceSantim  int) int{
// 	// 		r
// 	// 	}

// 	priceSantim := 300
// 	qty := 7

// 	subtotal := priceSantim * qty
// 	lineTotal(priceSantim, qty)
// 	serviceFeeSantim(subtotal)
// 	// deliveryFeeSantim("Bole")

// 	fmt.Println("Reciept: ", subtotal, lineTotal, serviceFeeSantim)

// }
