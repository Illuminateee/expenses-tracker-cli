package usecase

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/Illuminateee/expenses-tracker-cli/repository"
)

// ExpenseUseCase handles expense business logic
type ExpenseUseCase struct {
	expenseRepo *repository.ExpenseRepository
	budgetRepo  *repository.BudgetRepository
}

// NewExpenseUseCase creates a new expense use case
func NewExpenseUseCase(expenseRepo *repository.ExpenseRepository, budgetRepo *repository.BudgetRepository) *ExpenseUseCase {
	return &ExpenseUseCase{
		expenseRepo: expenseRepo,
		budgetRepo:  budgetRepo,
	}
}

// AddExpense adds a new expense
func (uc *ExpenseUseCase) AddExpense(description string, amount float64, category string) (*repository.Expense, error) {
	if description == "" {
		return nil, fmt.Errorf("description cannot be empty")
	}
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	expense := repository.Expense{
		Description: description,
		Amount:      amount,
		Category:    category,
		Date:        time.Now(),
	}

	created, err := uc.expenseRepo.Create(expense)
	if err != nil {
		return nil, err
	}

	// Check budget warning
	if err := uc.checkBudgetWarning(created.Date.Month(), created.Date.Year()); err != nil {
		// Just print warning, don't return error
		fmt.Printf("⚠️  WARNING: %s\n", err.Error())
	}

	return created, nil
}

// UpdateExpense updates an existing expense
func (uc *ExpenseUseCase) UpdateExpense(id int, description string, amount float64, category string) (*repository.Expense, error) {
	if description == "" {
		return nil, fmt.Errorf("description cannot be empty")
	}
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	// Get existing expense to preserve the date
	existing, err := uc.expenseRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	updates := repository.Expense{
		Description: description,
		Amount:      amount,
		Category:    category,
		Date:        existing.Date, // Preserve original date
	}

	updated, err := uc.expenseRepo.Update(id, updates)
	if err != nil {
		return nil, err
	}

	// Check budget warning
	if err := uc.checkBudgetWarning(updated.Date.Month(), updated.Date.Year()); err != nil {
		fmt.Printf("⚠️  WARNING: %s\n", err.Error())
	}

	return updated, nil
}

// DeleteExpense deletes an expense
func (uc *ExpenseUseCase) DeleteExpense(id int) error {
	return uc.expenseRepo.Delete(id)
}

// GetAllExpenses retrieves all expenses
func (uc *ExpenseUseCase) GetAllExpenses() ([]repository.Expense, error) {
	return uc.expenseRepo.GetAll()
}

// GetExpensesByCategory retrieves expenses by category
func (uc *ExpenseUseCase) GetExpensesByCategory(category string) ([]repository.Expense, error) {
	return uc.expenseRepo.GetByCategory(category)
}

// GetExpensesByMonth retrieves expenses for a specific month
func (uc *ExpenseUseCase) GetExpensesByMonth(month, year int) ([]repository.Expense, error) {
	if month < 1 || month > 12 {
		return nil, fmt.Errorf("month must be between 1 and 12")
	}
	return uc.expenseRepo.GetByMonth(month, year)
}

// GetTotalSummary calculates the total summary of all expenses
func (uc *ExpenseUseCase) GetTotalSummary() (float64, error) {
	expenses, err := uc.expenseRepo.GetAll()
	if err != nil {
		return 0, err
	}

	var total float64
	for _, expense := range expenses {
		total += expense.Amount
	}

	return total, nil
}

// GetMonthlySummary calculates the summary for a specific month
func (uc *ExpenseUseCase) GetMonthlySummary(month, year int) (float64, error) {
	if month < 1 || month > 12 {
		return 0, fmt.Errorf("month must be between 1 and 12")
	}

	expenses, err := uc.expenseRepo.GetByMonth(month, year)
	if err != nil {
		return 0, err
	}

	var total float64
	for _, expense := range expenses {
		total += expense.Amount
	}

	return total, nil
}

// GetCategorySummary calculates the summary grouped by category
func (uc *ExpenseUseCase) GetCategorySummary() (map[string]float64, error) {
	expenses, err := uc.expenseRepo.GetAll()
	if err != nil {
		return nil, err
	}

	summary := make(map[string]float64)
	for _, expense := range expenses {
		category := expense.Category
		if category == "" {
			category = "Uncategorized"
		}
		summary[category] += expense.Amount
	}

	return summary, nil
}

// ExportToCSV exports all expenses to a CSV file
func (uc *ExpenseUseCase) ExportToCSV(filename string) error {
	expenses, err := uc.expenseRepo.GetAll()
	if err != nil {
		return err
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "Description", "Amount", "Category", "Date", "Created At", "Updated At"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Write data
	for _, expense := range expenses {
		record := []string{
			strconv.Itoa(expense.ID),
			expense.Description,
			fmt.Sprintf("%.2f", expense.Amount),
			expense.Category,
			expense.Date.Format("2006-01-02"),
			expense.CreatedAt.Format("2006-01-02 15:04:05"),
			expense.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	return nil
}

// checkBudgetWarning checks if the expenses exceed the budget for a month
func (uc *ExpenseUseCase) checkBudgetWarning(month time.Month, year int) error {
	budget, err := uc.budgetRepo.GetBudget(int(month), year)
	if err != nil {
		// No budget set, no warning needed
		return nil
	}

	total, err := uc.GetMonthlySummary(int(month), year)
	if err != nil {
		return err
	}

	if total > budget.Amount {
		return fmt.Errorf("Budget exceeded for %s %d! Budget: $%.2f, Spent: $%.2f, Difference: $%.2f",
			month.String(), year, budget.Amount, total, total-budget.Amount)
	}

	return nil
}
