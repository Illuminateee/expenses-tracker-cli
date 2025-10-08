# Expense Tracker CLI

A comprehensive command-line expense tracking application built with Go.
Projects: https://roadmap.sh/projects/expense-tracker

## Features

### Core Features
- ✅ **Add expenses** with description and amount
- ✅ **Update existing expenses**
- ✅ **Delete expenses**
- ✅ **View all expenses**
- ✅ **View expense summary** (total and by category)
- ✅ **View monthly summary** for specific months

### Additional Features
- 📊 **Expense categories** - Organize expenses by category and filter by category
- 💰 **Monthly budgets** - Set budgets for each month with automatic warnings when exceeded
- 📄 **CSV export** - Export all expenses to CSV file for analysis

## Installation

### Prerequisites
- Go 1.25.1 or higher

### Build from Source

```bash
# Clone the repository
git clone https://github.com/Illuminateee/expenses-tracker-cli.git
cd expenses-tracker-cli

# Build the application
go build -o expense-tracker.exe ./cmd

# (Optional) Move to a directory in your PATH
# For example, on Windows:
move expense-tracker.exe C:\Windows\System32\
```

## Usage

### Add an Expense

```bash
# Add expense without category
expense-tracker add "Coffee" 4.50

# Add expense with category
expense-tracker add "Lunch at restaurant" 25.00 "Food & Dining"
expense-tracker add "Bus ticket" 2.50 "Transportation"
```

### Update an Expense

```bash
# Update expense with ID 1
expense-tracker update 1 "Dinner" 30.00 "Food & Dining"
```

### Delete an Expense

```bash
# Delete expense with ID 1
expense-tracker delete 1
```

### List Expenses

```bash
# List all expenses
expense-tracker list

# List expenses by category
expense-tracker list "Food & Dining"
```

### View Summary

```bash
# View total summary with category breakdown
expense-tracker summary

# View summary for a specific month (current year)
expense-tracker summary 10

# View summary for a specific month and year
expense-tracker summary 10 2025
```

### Set Monthly Budget

```bash
# Set budget for current year
expense-tracker budget set 10 1000

# Set budget for specific year
expense-tracker budget set 10 1000 2025

# List all budgets
expense-tracker budget list
```

### Export to CSV

```bash
# Export to default file (expenses.csv)
expense-tracker export

# Export to custom filename
expense-tracker export "october-expenses.csv"
```

## Common Categories

Here are some suggested categories you can use:
- Food & Dining
- Transportation
- Entertainment
- Shopping
- Utilities
- Healthcare
- Rent/Mortgage
- Insurance
- Education
- Personal Care
- Travel
- Other

## Data Storage

All data is stored locally in JSON files:
- **Location**: `~/.expense-tracker/` (in your home directory)
- **Files**:
  - `expenses.json` - All expense records
  - `budgets.json` - Monthly budget settings

## Project Structure

```
expenses-tracker-cli/
├── cmd/
│   └── main.go              # Application entry point
├── controller/
│   └── expense_controller.go # CLI command handlers
├── manager/
│   └── cli.go               # CLI interface and routing
├── repository/
│   ├── models.go            # Data models
│   ├── expense_repository.go # Expense data persistence
│   └── budget_repository.go  # Budget data persistence
├── usecase/
│   ├── expense_usecase.go   # Expense business logic
│   └── budget_usecase.go    # Budget business logic
├── go.mod
└── README.md
```

## Architecture

The application follows a clean architecture pattern with clear separation of concerns:

1. **Repository Layer** - Handles data persistence (JSON files)
2. **Use Case Layer** - Contains business logic
3. **Controller Layer** - Handles CLI commands and user interaction
4. **Manager Layer** - Routes commands to appropriate handlers

## Examples

### Typical Monthly Workflow

```bash
# Set monthly budget
expense-tracker budget set 11 2000

# Add expenses throughout the month
expense-tracker add "Groceries" 150.00 "Food & Dining"
expense-tracker add "Gas" 60.00 "Transportation"
expense-tracker add "Movie night" 40.00 "Entertainment"
expense-tracker add "Electric bill" 120.00 "Utilities"

# View current expenses
expense-tracker list

# Check monthly summary
expense-tracker summary 11

# Export for record keeping
expense-tracker export "november-2025.csv"
```

### Budget Warning Example

```bash
$ expense-tracker add "Shopping spree" 500.00 "Shopping"
✅ Expense added successfully (ID: 15)
Description: Shopping spree
Amount: $500.00
Category: Shopping
Date: 2025-11-15
⚠️  WARNING: Budget exceeded for November 2025! Budget: $2000.00, Spent: $2150.00, Difference: $150.00
```

## Help

For help and available commands:

```bash
expense-tracker help
```

## License

MIT License

## Author

Built with ❤️ using Go
