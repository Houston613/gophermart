package models

import "time"

type Balance struct {
	Current   float64 `json:"current"`   
	Withdrawn float64 `json:"withdrawn"`
}

type Withdrawal struct {
	Order       string    `json:"order"`        
	Sum         float64   `json:"sum"`          
	ProcessedAt time.Time `json:"processed_at"` 
	UserID      int       `json:"-"`           
}

type WithdrawRequest struct {
	Order string  `json:"order"` 
	Sum   float64 `json:"sum"`  
}
