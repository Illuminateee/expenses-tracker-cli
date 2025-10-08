package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// BudgetRepository handles budget data persistence
type BudgetRepository struct {
	filePath string
	data     *BudgetData
}

// NewBudgetRepository creates a new budget repository
func NewBudgetRepository(dataDir string) (*BudgetRepository, error) {
	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	filePath := filepath.Join(dataDir, "budgets.json")
	repo := &BudgetRepository{
		filePath: filePath,
	}

	// Load existing data or initialize new data
	if err := repo.load(); err != nil {
		return nil, err
	}

	return repo, nil
}

// load reads the budget data from file
func (r *BudgetRepository) load() error {
	// Check if file exists
	if _, err := os.Stat(r.filePath); os.IsNotExist(err) {
		// Initialize with empty data
		r.data = &BudgetData{
			Budgets:      []Budget{},
			NextID:       1,
			LastModified: time.Now(),
		}
		return r.save()
	}

	// Read file
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return fmt.Errorf("failed to read budget file: %w", err)
	}

	// Unmarshal JSON
	r.data = &BudgetData{}
	if err := json.Unmarshal(data, r.data); err != nil {
		return fmt.Errorf("failed to parse budget file: %w", err)
	}

	return nil
}

// save writes the budget data to file
func (r *BudgetRepository) save() error {
	r.data.LastModified = time.Now()

	// Marshal to JSON with indentation
	data, err := json.MarshalIndent(r.data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal budget data: %w", err)
	}

	// Write to file
	if err := os.WriteFile(r.filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write budget file: %w", err)
	}

	return nil
}

// SetBudget sets or updates a budget for a specific month and year
func (r *BudgetRepository) SetBudget(month, year int, amount float64) (*Budget, error) {
	// Check if budget already exists for this month/year
	for i := range r.data.Budgets {
		if r.data.Budgets[i].Month == month && r.data.Budgets[i].Year == year {
			// Update existing budget
			r.data.Budgets[i].Amount = amount
			r.data.Budgets[i].UpdatedAt = time.Now()

			if err := r.save(); err != nil {
				return nil, err
			}

			return &r.data.Budgets[i], nil
		}
	}

	// Create new budget
	budget := Budget{
		ID:        r.data.NextID,
		Month:     month,
		Year:      year,
		Amount:    amount,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	r.data.Budgets = append(r.data.Budgets, budget)
	r.data.NextID++

	if err := r.save(); err != nil {
		return nil, err
	}

	return &budget, nil
}

// GetBudget retrieves a budget for a specific month and year
func (r *BudgetRepository) GetBudget(month, year int) (*Budget, error) {
	for i := range r.data.Budgets {
		if r.data.Budgets[i].Month == month && r.data.Budgets[i].Year == year {
			return &r.data.Budgets[i], nil
		}
	}
	return nil, fmt.Errorf("budget for %d/%d not found", month, year)
}

// GetAll retrieves all budgets
func (r *BudgetRepository) GetAll() ([]Budget, error) {
	return r.data.Budgets, nil
}
