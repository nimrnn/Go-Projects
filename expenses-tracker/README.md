# Expenses Tracker

A simple expense tracker application to manage your finances. The application should allow users to add, delete, and view their expenses. The application also provide a summary of the expenses (optional: by specific month)

## Build

```bash
go build -o expenses-tracker
```

## Usage

```bash
- Users can add an expense with a description and amount.

- Users can update an expense.

- Users can delete an expense.

- Users can view all expenses.

- Users can view a summary of all expenses.

- Users can view a summary of expenses for a specific month (of current year).
```

| Flag            | Description                                               |
| --------------- | --------------------------------------------------------- |
| `-file`         | The file to track the expenses                            |
| `-add`          | Add an expense to track                                   |
| `-update`       | Update an expense                                         |
| `-delete`       | Delete an expense                                         |
| `-list`         | List all expenses                                         |
| `-summary`      | Summarize the expenses total                              |
| `-month`        | Optional: summarize the expenses total by specific month  |
| `-id`           | ID of an expense                                          |
| `-description`  | Description for an expense                                |
| `-amount`       | Amount for an expense                                     |

## Examples

```bash
./expenses-tracker -file expenses.json -add -description "Lunch at Chili's" -amount 20

./expenses-tracker -file expenses.json -update -id 2 -description "Lunch at Chili's with my friends" -amount 47

./expenses-tracker -file expenses.json -delete -id 2

./expenses-tracker -file expenses.json -list

./expenses-tracker -file expenses.json -summary -month 8
```
