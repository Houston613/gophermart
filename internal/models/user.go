package models

import "time"


//ничего кроме логина не отдаем в json - внутренняя информация
type User struct {
	ID           int       `json:"-"`     
	Login        string    `json:"login"` 
	PasswordHash string    `json:"-"`     
	CreatedAt    time.Time `json:"-"`    
}

type AuthRequest struct {
	Login    string `json:"login"`    
	Password string `json:"password"`
}
