# Expense Tracker

A command-line application for managing personal finances. Track your expenses, view summaries, and stay within budget with this simple yet powerful expense tracking tool.

**Project Reference:** https://roadmap.sh/projects/expense-tracker

## Features

### Core Features

- **Add Expenses**: Add new expenses with description and amount
- **Update Expenses**: Modify existing expense entries
- **Delete Expenses**: Remove expenses by ID
- **View All Expenses**: List all recorded expenses with date, description, and amount
- **View Summary**: Get total expenses for all time or specific months
- **Monthly Summaries**: View expense totals for a specific month of the current year

### Additional Features

- **Categories**: Organize expenses by category and filter by category
- **Budget Management**: Set monthly budgets and receive warnings when exceeded
- **Export to CSV**: Export your expense data to CSV format for external analysis

## Requirements

### System Requirements

- Go 1.25.0 or higher
- Command-line interface (terminal/bash)

### Data Storage

- Expenses are stored in JSON format (expenses.json)
- No external database required

## Installation

### Building from Source

```bash
cd expense-tracker
go build -o expense-tracker ./cmd/main.go
```

### Run Directly

```bash
go run ./cmd/main.go [command] [flags]
```

## Usage

### Add an Expense

```bash
expense-tracker add --description "Lunch" --amount 20
# Output: Expense added successfully (ID: 1)
```

### View All Expenses

```bash
expense-tracker list
# Output:
# ID  Date        Description  Amount
# 1   2024-08-06  Lunch        $20
# 2   2024-08-06  Dinner       $10
```

### View Summary of All Expenses

```bash
expense-tracker summary
# Output: Total expenses: $30
```

### View Summary for a Specific Month

```bash
expense-tracker summary --month 8
# Output: Total expenses for August: $20
```

### Delete an Expense

```bash
expense-tracker delete --id 2
# Output: Expense deleted successfully
```

## Project Structure

```
expense-tracker/
├── cmd/
│   └── main.go              # Entry point and CLI command handling
├── models/
│   └── expense.go           # Expense data model
├── repository/
│   └── json_repository.go   # Data persistence layer
├── usecase/
│   └── expense_usecase.go   # Business logic
├── expenses.json            # Expense data storage
└── go.mod                   # Go module definition
```

## Implementation Details

### Architecture

The application follows a clean architecture pattern with separation of concerns:

- **Models**: Data structures for expenses
- **Repository**: Handles data persistence (JSON file storage)
- **Usecase**: Contains business logic for expense operations
- **Main**: CLI interface and command handling

### Data Storage

Expenses are stored in `expenses.json` with the following structure:

```json
{
  "expenses": [
    {
      "id": 1,
      "date": "2024-08-06",
      "description": "Lunch",
      "amount": 20.0
    }
  ]
}
```

### Error Handling

The application includes validation for:

- Negative amounts
- Non-existent expense IDs
- Invalid input formats
- Missing required fields

## Future Enhancements

- [ ] Add expense categories and filtering
- [ ] Implement budget alerts
- [ ] CSV export functionality
- [ ] Database support
- [ ] Web interface
- [ ] Multi-user support
- [ ] Recurring expenses

## Contributing

Feel free to fork, modify, and improve this project!

## License

MIT
