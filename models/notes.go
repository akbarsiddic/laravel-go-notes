package models

import (
	"time"
)

type Notes struct {
	ID        int64      `json:"id"`
	Notes     string     `json:"notes"`
	Done      bool       `json:"isDone"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
