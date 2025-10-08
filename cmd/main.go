package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Illuminateee/expenses-tracker-cli/controller"
	"github.com/Illuminateee/expenses-tracker-cli/manager"
	"github.com/Illuminateee/expenses-tracker-cli/repository"
	"github.com/Illuminateee/expenses-tracker-cli/usecase"
)

func main() {
	// Get user home directory for data storage
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to get home directory: %v\n", err)
		os.Exit(1)
	}

	// Create data directory path
	dataDir := filepath.Join(homeDir, ".expense-tracker")

	// Initialize repositories
	expenseRepo, err := repository.NewExpenseRepository(dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to initialize expense repository: %v\n", err)
		os.Exit(1)
	}

	budgetRepo, err := repository.NewBudgetRepository(dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to initialize budget repository: %v\n", err)
		os.Exit(1)
	}

	// Initialize use cases
	expenseUC := usecase.NewExpenseUseCase(expenseRepo, budgetRepo)
	budgetUC := usecase.NewBudgetUseCase(budgetRepo, expenseRepo)

	// Initialize controller
	expenseController := controller.NewExpenseController(expenseUC, budgetUC)

	// Initialize CLI manager
	cli := manager.NewCLI(expenseController)

	// Run CLI with command-line arguments (skip program name)
	if err := cli.Run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
		os.Exit(1)
	}
}
