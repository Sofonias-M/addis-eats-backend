package main

import (
	"time"

	"github.com/Sofonias-M/addis-eats-backend.git/internal/auth"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/menu"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/order"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/user"
	// "github.com/IBT-MERN-STACK/addis-eats-backend/internal/auth"
	// "github.com/IBT-MERN-STACK/addis-eats-backend/internal/order"
	// "github.com/IBT-MERN-STACK/addis-eats-backend/internal/user"
)

// canView evaluates object-level read permissions (Gate 3 - BOLA Defense).
//
// Student Teaching Note:
// - Customer: Can only view an order if they created it (o.UserID == claims.Subject).
// - Courier: Can view an order if assigned to them or if unassigned (available for pickup).
// - Restaurant: Has platform-wide visibility to inspect active orders.
func (app *application) canView(claims *auth.Claims, o order.Order) bool {
	if claims == nil {
		return false
	}

	switch user.Role(claims.Role) {
	case user.RoleCustomer:
		return o.UserID == claims.Subject
	case user.RoleCourier:
		return o.CourierID == claims.Subject || o.CourierID == ""
	case user.RoleRestaurant:
		return true
	default:
		return false
	}
}

// canModify evaluates object-level write permissions (Gate 3 - BOLA Defense).
//
// - Courier: Can update workflow status for assigned or unassigned orders.
// - Restaurant: Can update status for any order.
// - Customer: Can only cancel their own order while it is still in the 'placed' status.
func (app *application) canModify(
	claims *auth.Claims,
	o order.Order,
	nextStatus order.Status,
) bool {
	if claims == nil {
		return false
	}

	switch user.Role(claims.Role) {
	case user.RoleCustomer:
		return o.UserID == claims.Subject &&
			o.Status == order.StatusPlaced &&
			nextStatus == order.StatusCancelled
	case user.RoleCourier:
		return o.CourierID == claims.Subject ||
			o.CourierID == ""
	case user.RoleRestaurant:
		return true
	default:
		return false
	}
}

type Order struct {
	ID          string      `json:"id"`
	Area        string      `json:"area"`
	Phone       string      `json:"phone"`
	Items       []menu.Dish `json:"items"`
	Status      Status      `json:"status"`
	TotalSantim int         `json:"total_santim"`
	PlacedAt    time.Time   `json:"placed_at"`
	UserID      string      `json:"user_id"`
	CourierID   string      `json:"courier_id,omitempty"`
}

claims, ok := authenticatedUserFrom(r)
if !ok {
	app.invalidToken(w, r)
	return
}

o := order.New(in.Area, in.Phone, items)
o.UserID = claims.Subject

if f.Status != "" {
	status, err := ParseStatus(f.Status)
	if err != nil {
		return nil, 0, err
	}
	if o.Status != status {
		continue
	}
}
