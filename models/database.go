package models

import "time"

type User struct {
	Id        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
}

type UserCredentials struct {
	Id               int       `json:"id"`
	UserId           int       `json:"user_id"`
	Email            string    `json:"email"`
	PwdHash          string    `json:"pwd_hash"`
	Phone            string    `json:"phone,omitempty"`
	RegistrationDate time.Time `json:"registration_date"`
}

type Product struct {
	Id          int     `json:"id"`
	Alias       string  `json:"alias"`
	Description string  `json:"description,omitempty"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Quantity    int16   `json:"quantity"`
}

type Order struct {
	Id          int       `json:"id"`
	UserId      int       `json:"user_id"`
	OrderDate   time.Time `json:"order_date"`
	TotalAmount float64   `json:"total_amount"`
	Status      string    `json:"status"`
	Description string    `json:"description,omitempty"`
}

type OrderItem struct {
	Id        int     `json:"id"`
	OrderId   int     `json:"order_id"`
	ProductId int     `json:"product_id,omitempty"`
	Price     float64 `json:"price"`
	Quantity  int16   `json:"quantity"`
}

type ProductPrice struct {
	Id            int       `json:"id"`
	ProductId     int       `json:"product_id"`
	Price         float64   `json:"price"`
	EffectiveFrom time.Time `json:"effective_from"`
	EffectiveTo   time.Time `json:"effective_to,omitzero"`
	Reason        string    `json:"reason,omitempty"`
}
