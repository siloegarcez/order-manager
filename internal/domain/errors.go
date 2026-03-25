package domain

import "errors"

var (
	ErrInvalidCustomerID   = errors.New("invalid customer id")
	ErrOrderRequiresItems  = errors.New("order requires at least one item")
	ErrInvalidCurrency     = errors.New("invalid currency")
	ErrInvalidProductID    = errors.New("invalid product id")
	ErrInvalidItemName     = errors.New("invalid item name")
	ErrInvalidQuantity     = errors.New("invalid item quantity")
	ErrInvalidItemPrice    = errors.New("invalid item price")
	ErrItemTotalMismatch   = errors.New("item total price does not match unit price times quantity")
	ErrInvalidShipping     = errors.New("invalid shipping info")
	ErrInvalidShippingCost = errors.New("invalid shipping cost")
	ErrInvalidBilling      = errors.New("invalid billing info")
	ErrInvalidPayment      = errors.New("invalid payment info")
)
