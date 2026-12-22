package catalog

type Product struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

func (p Product) TotalValue() float64 {
	return p.Price * float64(p.Stock)
}

func (p Product) IsAvailable() bool {
	return p.Stock > 0
}

func (p *Product) IncreaseStock(amount int) {
	p.Stock += amount
}

func (p *Product) DecreaseStock(amount int) error {
	if amount > p.Stock {
		return &InsufficientStockError{Requested: amount, Available: p.Stock}
	}

	p.Stock -= amount
	return nil
}

func (p *Product) IsValid() bool {
	return p.Name != "" && p.Price > 0 && p.Stock >= 0
}
