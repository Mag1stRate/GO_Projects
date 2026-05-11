package Stc

import "time"

type Expense struct {
	Cost float64   `json:"Cost"`
	Date time.Time `json:"Date"`
	Type string    `json:"Type"`
	Note string    `json:"Note"`
	ID   int       `json:"ID"`
}
