package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ExpenseRepository handles expense data persistence
type ExpenseRepository struct {
	filePath string
	data     *ExpenseData
}

// NewExpenseRepository creates a new expense repository
func NewExpenseRepository(dataDir string) (*ExpenseRepository, error) {
	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	filePath := filepath.Join(dataDir, "expenses.json")
	repo := &ExpenseRepository{
		filePath: filePath,
	}

	// Load existing data or initialize new data
	if err := repo.load(); err != nil {
		return nil, err
	}

	return repo, nil
}

// load reads the expense data from file
func (r *ExpenseRepository) load() error {
	// Check if file exists
	if _, err := os.Stat(r.filePath); os.IsNotExist(err) {
		// Initialize with empty data
		r.data = &ExpenseData{
			Expenses:     []Expense{},
			NextID:       1,
			LastModified: time.Now(),
		}
		return r.save()
	}

	// Read file
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return fmt.Errorf("failed to read expense file: %w", err)
	}

	// Unmarshal JSON
	r.data = &ExpenseData{}
	if err := json.Unmarshal(data, r.data); err != nil {
		return fmt.Errorf("failed to parse expense file: %w", err)
	}

	return nil
}

// save writes the expense data to file
func (r *ExpenseRepository) save() error {
	r.data.LastModified = time.Now()

	// Marshal to JSON with indentation
	data, err := json.MarshalIndent(r.data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal expense data: %w", err)
	}

	// Write to file
	if err := os.WriteFile(r.filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write expense file: %w", err)
	}

	return nil
}

// Create adds a new expense
func (r *ExpenseRepository) Create(expense Expense) (*Expense, error) {
	expense.ID = r.data.NextID
	expense.CreatedAt = time.Now()
	expense.UpdatedAt = time.Now()

	r.data.Expenses = append(r.data.Expenses, expense)
	r.data.NextID++

	if err := r.save(); err != nil {
		return nil, err
	}

	return &expense, nil
}

// GetByID retrieves an expense by ID
func (r *ExpenseRepository) GetByID(id int) (*Expense, error) {
	for i := range r.data.Expenses {
		if r.data.Expenses[i].ID == id {
			return &r.data.Expenses[i], nil
		}
	}
	return nil, fmt.Errorf("expense with ID %d not found", id)
}

// GetAll retrieves all expenses
func (r *ExpenseRepository) GetAll() ([]Expense, error) {
	return r.data.Expenses, nil
}

// Update updates an existing expense
func (r *ExpenseRepository) Update(id int, updates Expense) (*Expense, error) {
	for i := range r.data.Expenses {
		if r.data.Expenses[i].ID == id {
			// Preserve ID, CreatedAt
			updates.ID = r.data.Expenses[i].ID
			updates.CreatedAt = r.data.Expenses[i].CreatedAt
			updates.UpdatedAt = time.Now()

			r.data.Expenses[i] = updates

			if err := r.save(); err != nil {
				return nil, err
			}

			return &r.data.Expenses[i], nil
		}
	}
	return nil, fmt.Errorf("expense with ID %d not found", id)
}

// Delete removes an expense by ID
func (r *ExpenseRepository) Delete(id int) error {
	for i := range r.data.Expenses {
		if r.data.Expenses[i].ID == id {
			// Remove expense from slice
			r.data.Expenses = append(r.data.Expenses[:i], r.data.Expenses[i+1:]...)
			return r.save()
		}
	}
	return fmt.Errorf("expense with ID %d not found", id)
}

// GetByCategory retrieves expenses by category
func (r *ExpenseRepository) GetByCategory(category string) ([]Expense, error) {
	var expenses []Expense
	for _, expense := range r.data.Expenses {
		if expense.Category == category {
			expenses = append(expenses, expense)
		}
	}
	return expenses, nil
}

// GetByMonth retrieves expenses for a specific month and year
func (r *ExpenseRepository) GetByMonth(month, year int) ([]Expense, error) {
	var expenses []Expense
	for _, expense := range r.data.Expenses {
		if expense.Date.Month() == time.Month(month) && expense.Date.Year() == year {
			expenses = append(expenses, expense)
		}
	}
	return expenses, nil
}
