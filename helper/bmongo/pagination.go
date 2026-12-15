package bmongo

import (
	"errors"
	"math"
)

// PageBounds validates pagination at the storage boundary.
func PageBounds(page, pageSize int64) (skip, limit int64, err error) {
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return 0, 0, errors.New("page must be positive and pageSize must be between 1 and 100")
	}
	if page-1 > math.MaxInt64/pageSize {
		return 0, 0, errors.New("page offset is too large")
	}
	return (page - 1) * pageSize, pageSize, nil
}
