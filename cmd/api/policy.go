package main

import (
	"github.com/Sofonias-M/addis-eats-backend.git/internal/auth"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/order"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/user"
)

// canView evaluates object-level read permissions.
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

// canModify evaluates object-level write permissions.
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
