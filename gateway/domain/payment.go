package domain

import "errors"

var Invalid = errors.New("dados inválidos")
var Conflict = errors.New("ordem conflitante ou decisão já encerrada")
var Missing = errors.New("ordem inexistente")

type Order struct {
	ID     string `json:"id"`
	Cents  int    `json:"cents"`
	Device string `json:"device"`
}
type Payment struct {
	Order
	State  string `json:"state"`
	Score  *int   `json:"score"`
	Reason string `json:"reason"`
}

func New(o Order) (Payment, error) {
	if o.ID == "" || o.Cents < 1 || o.Cents > 10000000 || (o.Device != "novo" && o.Device != "conhecido") {
		return Payment{}, Invalid
	}
	return Payment{Order: o, State: "pendente"}, nil
}
func (p *Payment) Review(decision string) error {
	if decision != "aprovado" && decision != "recusado" {
		return Invalid
	}
	if p.State != "revisão" {
		return Conflict
	}
	p.State = decision
	p.Reason = "Decisão manual"
	return nil
}
