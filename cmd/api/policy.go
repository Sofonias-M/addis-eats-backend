package main

import (
	"github.com/Sofonias-M/addis-eats-backend.git/internal/auth"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/order"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/user"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/menu"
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


// canModifyDish evaluates write permissions for restaurant menu assets.
// Ensures only users holding the 'restaurant' role can upload or alter dish images.
func (app *application) canModifyDish(claims *auth.Claims, d menu.Dish) bool {
	if claims == nil {
		return false
	}

	return user.Role(claims.Role) == user.RoleRestaurant
}