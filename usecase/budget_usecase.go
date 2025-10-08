package usecase

import (
	"fmt"

	"github.com/Illuminateee/expenses-tracker-cli/repository"
)

// BudgetUseCase handles budget business logic
type BudgetUseCase struct {
	budgetRepo  *repository.BudgetRepository
	expenseRepo *repository.ExpenseRepository
}

// NewBudgetUseCase creates a new budget use case
func NewBudgetUseCase(budgetRepo *repository.BudgetRepository, expenseRepo *repository.ExpenseRepository) *BudgetUseCase {
	return &BudgetUseCase{
		budgetRepo:  budgetRepo,
		expenseRepo: expenseRepo,
	}
}

// SetBudget sets a budget for a specific month and year
func (uc *BudgetUseCase) SetBudget(month, year int, amount float64) (*repository.Budget, error) {
	if month < 1 || month > 12 {
		return nil, fmt.Errorf("month must be between 1 and 12")
	}
	if amount <= 0 {
		return nil, fmt.Errorf("budget amount must be greater than 0")
	}

	return uc.budgetRepo.SetBudget(month, year, amount)
}

// GetBudget retrieves a budget for a specific month and year
func (uc *BudgetUseCase) GetBudget(month, year int) (*repository.Budget, error) {
	if month < 1 || month > 12 {
		return nil, fmt.Errorf("month must be between 1 and 12")
	}
	return uc.budgetRepo.GetBudget(month, year)
}

// GetAllBudgets retrieves all budgets
func (uc *BudgetUseCase) GetAllBudgets() ([]repository.Budget, error) {
	return uc.budgetRepo.GetAll()
}

// GetBudgetStatus gets the budget status for a specific month
func (uc *BudgetUseCase) GetBudgetStatus(month, year int) (budget float64, spent float64, remaining float64, err error) {
	if month < 1 || month > 12 {
		return 0, 0, 0, fmt.Errorf("month must be between 1 and 12")
	}

	b, err := uc.budgetRepo.GetBudget(month, year)
	if err != nil {
		return 0, 0, 0, err
	}

	expenses, err := uc.expenseRepo.GetByMonth(month, year)
	if err != nil {
		return 0, 0, 0, err
	}

	var total float64
	for _, expense := range expenses {
		total += expense.Amount
	}

	return b.Amount, total, b.Amount - total, nil
}
