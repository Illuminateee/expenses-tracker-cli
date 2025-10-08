package manager

import (
	"fmt"

	"github.com/Illuminateee/expenses-tracker-cli/controller"
)

// CLI manages the command-line interface
type CLI struct {
	controller *controller.ExpenseController
}

// NewCLI creates a new CLI manager
func NewCLI(controller *controller.ExpenseController) *CLI {
	return &CLI{
		controller: controller,
	}
}

// Run processes the command-line arguments
func (cli *CLI) Run(args []string) error {
	if len(args) < 1 {
		cli.printUsage()
		return nil
	}

	command := args[0]
	cmdArgs := args[1:]

	switch command {
	case "add":
		return cli.controller.Add(cmdArgs)
	case "update":
		return cli.controller.Update(cmdArgs)
	case "delete":
		return cli.controller.Delete(cmdArgs)
	case "list":
		return cli.controller.List(cmdArgs)
	case "summary":
		return cli.controller.Summary(cmdArgs)
	case "export":
		return cli.controller.Export(cmdArgs)
	case "budget":
		return cli.handleBudgetCommand(cmdArgs)
	case "help", "--help", "-h":
		cli.printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command: %s\nUse 'help' to see available commands", command)
	}
}

// handleBudgetCommand handles budget subcommands
func (cli *CLI) handleBudgetCommand(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: budget <set|list> [args...]")
	}

	subcommand := args[0]
	subArgs := args[1:]

	switch subcommand {
	case "set":
		return cli.controller.SetBudget(subArgs)
	case "list":
		return cli.controller.ListBudgets(subArgs)
	default:
		return fmt.Errorf("unknown budget subcommand: %s\nAvailable: set, list", subcommand)
	}
}

// printUsage prints the usage information
func (cli *CLI) printUsage() {
	usage := `
┌─────────────────────────────────────────────────────────────────┐
│              💰 Expense Tracker CLI                             │
└─────────────────────────────────────────────────────────────────┘

USAGE:
  expense-tracker <command> [arguments]

COMMANDS:
  add <description> <amount> [category]
      Add a new expense
      Example: add "Coffee" 4.50 "Food"

  update <id> <description> <amount> [category]
      Update an existing expense
      Example: update 1 "Lunch" 12.00 "Food"

  delete <id>
      Delete an expense by ID
      Example: delete 1

  list [category]
      List all expenses or filter by category
      Example: list
      Example: list "Food"

  summary [month] [year]
      View expense summary
      - No args: Total summary with category breakdown
      - With month: Summary for specific month (current year)
      - With month and year: Summary for specific month and year
      Example: summary
      Example: summary 10
      Example: summary 10 2025

  export [filename]
      Export expenses to CSV file (default: expenses.csv)
      Example: export
      Example: export "my-expenses.csv"

  budget set <month> <amount> [year]
      Set a budget for a specific month
      Example: budget set 10 1000
      Example: budget set 10 1000 2025

  budget list
      List all budgets
      Example: budget list

  help
      Show this help message

CATEGORIES:
  You can use any category name you want. Common categories:
  - Food & Dining
  - Transportation
  - Entertainment
  - Shopping
  - Utilities
  - Healthcare
  - Other

NOTES:
  - Months are numbered 1-12 (1=January, 12=December)
  - Amounts should be positive numbers
  - The app will warn you when you exceed your monthly budget
  - All data is stored in JSON files in the 'data' directory
`
	fmt.Println(usage)
}
