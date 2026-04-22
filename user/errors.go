package user

import "errors"

var ErrBalanceBelowZero = errors.New("Amount of product is very high for transaction")
var ErrAccountNotFound = errors.New("Such account not found")