package application

import "radar/domain"

type Repository interface {
	Create(domain.Payment) (domain.Payment, error)
	Find(string) (domain.Payment, error)
	List() ([]domain.Payment, error)
	SaveReview(domain.Payment) error
}
type Service struct{ Orders Repository }

func (s Service) Submit(o domain.Order) (domain.Payment, error) {
	p, err := domain.New(o)
	if err != nil {
		return p, err
	}
	stored, err := s.Orders.Create(p)
	if err == nil && stored.Order != o {
		return domain.Payment{}, domain.Conflict
	}
	return stored, err
}
func (s Service) Review(id, decision string) (domain.Payment, error) {
	p, err := s.Orders.Find(id)
	if err != nil {
		return p, err
	}
	if err = p.Review(decision); err != nil {
		return p, err
	}
	return p, s.Orders.SaveReview(p)
}
