package repository

import "time"

// Expense represents an expense entry
type Expense struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Date        time.Time `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Budget represents a monthly budget
type Budget struct {
	ID        int       `json:"id"`
	Month     int       `json:"month"` // 1-12
	Year      int       `json:"year"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ExpenseData holds all expenses
type ExpenseData struct {
	Expenses     []Expense `json:"expenses"`
	NextID       int       `json:"next_id"`
	LastModified time.Time `json:"last_modified"`
}

// BudgetData holds all budgets
type BudgetData struct {
	Budgets      []Budget  `json:"budgets"`
	NextID       int       `json:"next_id"`
	LastModified time.Time `json:"last_modified"`
}
