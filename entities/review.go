package entities

import (
	"time"
)

type Review struct {
	ID         int
	Rating     int
	Review     string
	Media      []string
	Product    Product
	User       User
	Timestamp  time.Time
	Deleted_at time.Time
	// State      state.ReviewState
}

// func (r *Review) SetState(s state.ReviewState) error {
// 	r.State = s
// 	return nil
// }
