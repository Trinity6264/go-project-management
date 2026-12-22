package model

import "time"

type UserModel struct {
	Id        string    `json:"id"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Password  string    `json:"password"`
}
