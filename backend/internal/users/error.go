package users

import (
	"fmt"

	"github.com/KochKevin/effective-spoon-v2/internal/apperrors"
)

var ErrNotAdmin = fmt.Errorf("not an admin: %w", apperrors.ErrForbidden)
