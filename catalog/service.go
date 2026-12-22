package catalog

type Item interface {
	TotalValue() float64
}

type Service struct {
	Name       string
	Hours      int
	HourlyRate float64
}

func (s Service) TotalValue() float64 {
	return float64(s.Hours) * float64(s.HourlyRate)
}
