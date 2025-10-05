package domain

import "time"

type Notes struct {
	Id        string
	Title     string
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}