package apperrors 

import "errors"

var Unauthorized = errors.New("Unauthorized")
var Forbidden = errors.New("Forbidden")
