package controller

import (
	"fmt"
	"strconv"
	"time"

	"github.com/Illuminateee/expenses-tracker-cli/repository"
	"github.com/Illuminateee/expenses-tracker-cli/usecase"
)

// ExpenseController handles expense CLI commands
type ExpenseController struct {
	expenseUC *usecase.ExpenseUseCase
	budgetUC  *usecase.BudgetUseCase
}

// NewExpenseController creates a new expense controller
func NewExpenseController(expenseUC *usecase.ExpenseUseCase, budgetUC *usecase.BudgetUseCase) *ExpenseController {
	return &ExpenseController{
		expenseUC: expenseUC,
		budgetUC:  budgetUC,
	}
}

// Add handles the add expense command
func (c *ExpenseController) Add(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: add <description> <amount> [category]")
	}

	description := args[0]
	amount, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return fmt.Errorf("invalid amount: %s", args[1])
	}

	category := ""
	if len(args) >= 3 {
		category = args[2]
	}

	expense, err := c.expenseUC.AddExpense(description, amount, category)
	if err != nil {
		return err
	}

	fmt.Printf("✅ Expense added successfully (ID: %d)\n", expense.ID)
	fmt.Printf("Description: %s\n", expense.Description)
	fmt.Printf("Amount: $%.2f\n", expense.Amount)
	if expense.Category != "" {
		fmt.Printf("Category: %s\n", expense.Category)
	}
	fmt.Printf("Date: %s\n", expense.Date.Format("2006-01-02"))

	return nil
}

// Update handles the update expense command
func (c *ExpenseController) Update(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: update <id> <description> <amount> [category]")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid ID: %s", args[0])
	}

	description := args[1]
	amount, err := strconv.ParseFloat(args[2], 64)
	if err != nil {
		return fmt.Errorf("invalid amount: %s", args[2])
	}

	category := ""
	if len(args) >= 4 {
		category = args[3]
	}

	expense, err := c.expenseUC.UpdateExpense(id, description, amount, category)
	if err != nil {
		return err
	}

	fmt.Printf("✅ Expense updated successfully (ID: %d)\n", expense.ID)
	fmt.Printf("Description: %s\n", expense.Description)
	fmt.Printf("Amount: $%.2f\n", expense.Amount)
	if expense.Category != "" {
		fmt.Printf("Category: %s\n", expense.Category)
	}

	return nil
}

// Delete handles the delete expense command
func (c *ExpenseController) Delete(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: delete <id>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid ID: %s", args[0])
	}

	if err := c.expenseUC.DeleteExpense(id); err != nil {
		return err
	}

	fmt.Printf("✅ Expense deleted successfully (ID: %d)\n", id)
	return nil
}

// List handles the list expenses command
func (c *ExpenseController) List(args []string) error {
	var category string
	if len(args) > 0 {
		category = args[0]
	}

	var expenseList []repository.Expense
	var err error

	if category != "" {
		expenseList, err = c.expenseUC.GetExpensesByCategory(category)
		if err != nil {
			return err
		}
		fmt.Printf("📋 Expenses in category '%s':\n\n", category)
	} else {
		expenseList, err = c.expenseUC.GetAllExpenses()
		if err != nil {
			return err
		}
		fmt.Println("📋 All Expenses:\n")
	}

	if len(expenseList) == 0 {
		fmt.Println("No expenses found.")
		return nil
	}

	// Print table header
	fmt.Printf("%-5s %-25s %-12s %-15s %-12s\n", "ID", "Description", "Amount", "Category", "Date")
	fmt.Println("────────────────────────────────────────────────────────────────────────")

	var total float64
	for _, expense := range expenseList {
		cat := expense.Category
		if cat == "" {
			cat = "Uncategorized"
		}
		fmt.Printf("%-5d %-25s $%-11.2f %-15s %-12s\n",
			expense.ID,
			truncateString(expense.Description, 25),
			expense.Amount,
			truncateString(cat, 15),
			expense.Date.Format("2006-01-02"))
		total += expense.Amount
	}

	fmt.Println("────────────────────────────────────────────────────────────────────────")
	fmt.Printf("Total: $%.2f\n", total)

	return nil
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// Summary handles the summary command
func (c *ExpenseController) Summary(args []string) error {
	if len(args) == 0 {
		// Total summary
		total, err := c.expenseUC.GetTotalSummary()
		if err != nil {
			return err
		}

		fmt.Println("💰 Total Summary:")
		fmt.Printf("Total Expenses: $%.2f\n\n", total)

		// Category summary
		categorySummary, err := c.expenseUC.GetCategorySummary()
		if err != nil {
			return err
		}

		if len(categorySummary) > 0 {
			fmt.Println("By Category:")
			for category, amount := range categorySummary {
				fmt.Printf("  %s: $%.2f\n", category, amount)
			}
		}

		return nil
	}

	// Monthly summary
	month, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid month: %s", args[0])
	}

	year := time.Now().Year()
	if len(args) >= 2 {
		year, err = strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid year: %s", args[1])
		}
	}

	total, err := c.expenseUC.GetMonthlySummary(month, year)
	if err != nil {
		return err
	}

	monthName := time.Month(month).String()
	fmt.Printf("💰 Summary for %s %d:\n", monthName, year)
	fmt.Printf("Total Expenses: $%.2f\n", total)

	// Check budget status
	budget, spent, remaining, err := c.budgetUC.GetBudgetStatus(month, year)
	if err == nil {
		fmt.Printf("\n📊 Budget Status:\n")
		fmt.Printf("Budget: $%.2f\n", budget)
		fmt.Printf("Spent: $%.2f\n", spent)
		if remaining >= 0 {
			fmt.Printf("Remaining: $%.2f ✅\n", remaining)
		} else {
			fmt.Printf("Over Budget: $%.2f ⚠️\n", -remaining)
		}
	}

	return nil
}

// Export handles the export command
func (c *ExpenseController) Export(args []string) error {
	filename := "expenses.csv"
	if len(args) > 0 {
		filename = args[0]
	}

	if err := c.expenseUC.ExportToCSV(filename); err != nil {
		return err
	}

	fmt.Printf("✅ Expenses exported to %s\n", filename)
	return nil
}

// SetBudget handles the set budget command
func (c *ExpenseController) SetBudget(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: budget set <month> <amount> [year]")
	}

	month, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid month: %s", args[0])
	}

	amount, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return fmt.Errorf("invalid amount: %s", args[1])
	}

	year := time.Now().Year()
	if len(args) >= 3 {
		year, err = strconv.Atoi(args[2])
		if err != nil {
			return fmt.Errorf("invalid year: %s", args[2])
		}
	}

	budget, err := c.budgetUC.SetBudget(month, year, amount)
	if err != nil {
		return err
	}

	monthName := time.Month(month).String()
	fmt.Printf("✅ Budget set for %s %d: $%.2f\n", monthName, year, budget.Amount)

	return nil
}

// ListBudgets handles the list budgets command
func (c *ExpenseController) ListBudgets(args []string) error {
	budgets, err := c.budgetUC.GetAllBudgets()
	if err != nil {
		return err
	}

	if len(budgets) == 0 {
		fmt.Println("No budgets set.")
		return nil
	}

	fmt.Println("📊 Budgets:\n")
	fmt.Printf("%-15s %-10s %-12s\n", "Month", "Year", "Amount")
	fmt.Println("─────────────────────────────────────────")

	for _, budget := range budgets {
		monthName := time.Month(budget.Month).String()
		fmt.Printf("%-15s %-10d $%-11.2f\n", monthName, budget.Year, budget.Amount)
	}

	return nil
}
