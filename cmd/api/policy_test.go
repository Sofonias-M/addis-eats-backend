package main

import (
	"testing"

	"github.com/Sofonias-M/addis-eats-backend.git/internal/auth"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/order"
	"github.com/Sofonias-M/addis-eats-backend.git/internal/user"
	"github.com/golang-jwt/jwt/v5"
)

func TestCanView(t *testing.T) {
	app := &application{}

	customer := &auth.Claims{
		Role: string(user.RoleCustomer),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "customer-1",
		},
	}

	ownOrder := order.Order{UserID: "customer-1"}
	otherOrder := order.Order{UserID: "customer-2"}

	if !app.canView(customer, ownOrder) {
		t.Fatal("customer must be able to view their own order")
	}

	if app.canView(customer, otherOrder) {
		t.Fatal("customer must not be able to view another customer's order")
	}
}

func TestCustomerCannotCancelDeliveredOrder(t *testing.T) {
	app := &application{}

	customer := &auth.Claims{
		Role: string(user.RoleCustomer),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "customer-1",
		},
	}

	o := order.Order{
		UserID: "customer-1",
		Status: order.StatusDelivered,
	}

	if app.canModify(customer, o, order.StatusCancelled) {
		t.Fatal("customer must not cancel a delivered order")
	}
}

func TestCourierCanViewUnassignedOrder(t *testing.T) {
	app := &application{}

	courier := &auth.Claims{
		Role: string(user.RoleCourier),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "courier-1",
		},
	}

	o := order.Order{CourierID: ""}

	if !app.canView(courier, o) {
		t.Fatal("courier must be able to view unassigned orders")
	}
}
