package main

import (
	"fmt"
	"flag"
	"encoding/json"
	"io"
	"os"
	"time"
)

type Options struct {
	File			string
	Add				bool
	Update			bool
	Delete			bool
	List			bool
	Summary			bool
	ID				int
	Description		string
	Amount			int
	Month			int
}

type Expense struct {
	ID				int
	Date			string
	Description		string
	Amount			int
}

func parseFlags(args []string, stderr io.Writer) (Options, error) {
	var o Options

	fs := flag.NewFlagSet("expense-tracker", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fs.PrintDefaults()
	}

	fs.StringVar(&o.File, "file", "", "a .json file to track expenses.")
	fs.BoolVar(&o.Add, "add", false, "add a new expense to the tracker.")
	fs.BoolVar(&o.Update, "update", false, "update an existing expense.")
	fs.BoolVar(&o.Delete, "delete", false, "delete an expense from the tracker.")
	fs.BoolVar(&o.List, "list", false, "list all expenses.")
	fs.BoolVar(&o.Summary, "summary", false, "view a summary of all expenses.")
	fs.IntVar(&o.ID, "id", -1, "the ID of an expense.")
	fs.StringVar(&o.Description, "description", "", "the description for an expense.")
	fs.IntVar(&o.Amount, "amount", -1, "the amount for an expense.")
	fs.IntVar(&o.Month, "month", -1, "use with 'summary' to only get the expenses summary for specific month.")

	if err := fs.Parse(args); err != nil {
		return Options{}, fmt.Errorf("parse flags: %w", err)
	}

	return o, nil
}

func (o *Options) validate() error {
	if o.File == "" {
		return fmt.Errorf("arguments not satisfied, file name is required to track the expenses.")
	}

	if !o.Add && !o.Update && !o.Delete && !o.List && !o.Summary {
		return fmt.Errorf("arguments not satisfied, please choose the following: 'add', 'update', 'delete', 'list', 'summary'")
	}

	if o.Add {
		if o.Description == "" || o.Amount <= 0 {
			return fmt.Errorf("arguments not satisfied, the description and amount for an expense is required.")
		}
	}

	if o.Update {
		if o.ID <= 0 {
			return fmt.Errorf("arguments not satisfied, the ID must currently exists in the tracker.")
		}

		if o.Description == "" && o.Amount <= 0 {
			return fmt.Errorf("arguments not satisfied, either new description or amount is required to update an existing expense.")
		}
	}

	if o.Delete && o.ID <= 0 {
		return fmt.Errorf("arguments not satisfied, the ID must currently exists in the tracker.")
	}

	if o.Summary {
		if o.Month != -1 {
			if o.Month <= 0 || o.Month > 12 {
				return fmt.Errorf("arguments not satisfied, invalid month being requested (format: 1-12)")
			}
		}
	}

	return nil
}

func loadExpenses(file string) ([]Expense, error) {
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return []Expense{}, nil
	}

	bytes, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	if len(bytes) == 0 {
		return []Expense{}, nil
	}

	var expenses []Expense

	if err := json.Unmarshal(bytes, &expenses); err != nil {
		return nil, fmt.Errorf("unmarshal json: %w", err)
	}

	return expenses, nil
}

func saveExpenses(file string, expenses []Expense) error {
	bytes, err := json.MarshalIndent(expenses, "", "	")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	return os.WriteFile(file, bytes, 0644)
}

func addExpense(file, description string, amount int) error {
	expenses, err := loadExpenses(file)
	if err != nil {
		return err
	}

	newID := 1

	if len(expenses) != 0 {
		newID = expenses[len(expenses) - 1].ID + 1
	}

	now := time.Now().Format("02-01-2006")

	newExpense := Expense{
		ID: newID,
		Date: now,
		Description: description,
		Amount: amount,
	}

	expenses = append(expenses, newExpense)

	return saveExpenses(file, expenses)
}

func updateExpense(file string, id int, newDescription string, newAmount int) error {
	expenses, err := loadExpenses(file)
	if err != nil {
		return err
	}

	found := false

	for i := range expenses {
		if expenses[i].ID == id {
			if newDescription != "" {
				expenses[i].Description = newDescription
			}

			if newAmount != -1 {
				expenses[i].Amount = newAmount
			}

			expenses[i].Date = time.Now().Format("02-01-2006")

			found = true

			break
		}
	}

	if !found {
		return fmt.Errorf("arguments not satisfied, the ID must currently exists in the tracker.")
	}

	return saveExpenses(file, expenses)
}

func deleteExpense(file string, id int) error {
	expenses, err := loadExpenses(file)
	if err != nil {
		return err
	}

	indexToRemove := -1

	for i, expense := range  expenses {
		if expense.ID == id {
			indexToRemove = i

			break
		}
	}

	if indexToRemove == -1 {
		return fmt.Errorf("arguments not satisfied, the ID must currently exists in the tracker.")
	}

	expenses = append(expenses[:indexToRemove], expenses[indexToRemove+1:]...)

	return saveExpenses(file, expenses)
}

func listExpenses(file string) error {
	expenses, err := loadExpenses(file)
	if err != nil {
		return err
	}

	for _, expense := range expenses {
		fmt.Printf("ID: %d\n", expense.ID)
		fmt.Printf("Date: %s\n", expense.Date)
		fmt.Printf("Description: %s\n", expense.Description)
		fmt.Printf("Amount: $%d\n\n", expense.Amount)
	}

	return nil
}

func summaryExpenses(file string, month int) error {
	expenses, err := loadExpenses(file)
	if err != nil {
		return err
	}

	now := time.Now()
	sum := 0

	for _, expense := range expenses {
		if month != -1 {
			d, err := time.Parse("02-01-2006", expense.Date)
			if err != nil {
				return fmt.Errorf("parse date of expense %d: %w", expense.ID, err)
			}

			if int(d.Month()) != month || d.Year() != now.Year() {
				continue
			}
		}
		
		sum += expense.Amount
	}

	if month == -1 {
		fmt.Printf("total expenses: $%d\n", sum)
	} else {
		fmt.Printf("total expenses for %s: $%d\n", time.Month(month), sum)
	}

	return nil
}

func run(args []string, stderr io.Writer) error {
	o, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}

	if err := o.validate(); err != nil {
		return err
	}

	if o.Add {
		return addExpense(o.File, o.Description, o.Amount)
	}

	if o.Update {
		return updateExpense(o.File, o.ID, o.Description, o.Amount)
	}

	if o.Delete {
		return deleteExpense(o.File, o.ID)
	}

	if o.List {
		return listExpenses(o.File)
	}

	if o.Summary {
		return summaryExpenses(o.File, o.Month)
	}

	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
