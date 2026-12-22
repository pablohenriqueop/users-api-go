package catalog

import "fmt"

type InsufficientStockError struct {
	Requested int
	Available int
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("requested %d and Available is %d", e.Requested, e.Available)
}
