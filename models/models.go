package models

import "time"

type User struct {
	ID           int
	Login        string
	PasswordHash string
	CreatedAt    time.Time
}

type Event struct {
	ID          int
	UserID      int
	Title       string
	Description string
	EventDate   time.Time
	EventTime   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
