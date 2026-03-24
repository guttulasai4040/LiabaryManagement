package models

import "time"

type Fine struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	BorrowID  int       `json:"borrow_id"`
	Amount    float64   `json:"amount"`
	Paid      bool      `json:"paid"`
	CreatedAt time.Time `json:"created_at"`
}
