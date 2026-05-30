package models

type Payment struct {
	ID string `json:"id"`
	Amount int `json:"amount"`
	Customer string `json:"customer"`
	Status string `json:"status"`
}

type PaymentResponse struct {
	Customer string `json:"customer"`
	Amount int `json:"amount"`
	Status string `json:"status"`
}