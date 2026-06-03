package models

import "time"

type OrderStatus string

const (
	StatusNew        OrderStatus = "NEW"        
	StatusProcessing OrderStatus = "PROCESSING" 
	StatusInvalid    OrderStatus = "INVALID"   
	StatusProcessed  OrderStatus = "PROCESSED"  
)

type Order struct {
	Number     string      `json:"number"`            
	Status     OrderStatus `json:"status"`            
	Accrual    *float64    `json:"accrual,omitempty"` 
	UploadedAt time.Time   `json:"uploaded_at"`        
	UserID     int         `json:"-"`                 
}

type AccrualResponse struct {
	Order   string  `json:"order"`           
	Status  string  `json:"status"`          
	Accrual float64 `json:"accrual,omitempty"`
}
