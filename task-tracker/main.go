package main

import (
	"flag"
	"fmt"
	"strings"
	"io"
	"time"
	"os"
	"encoding/json"
)

type Options struct {
	File		string
	Action		string
	ID			int
	Description	string
	Status		string
}

type Task struct {
	ID			int
	Description	string
	Status		string
	CreatedAt	string
	UpdatedAt	string
}

// parseFlags()
// - what it needs: command-line arguments slice ([]string) and an error output writer (io.Writer)
// - initializes a new flag set using flag.NewFlagSet with continue-on-error behavior
// - sets up flag definitions for file, add, edit, delete, list, id, description, and status
// - defines a custom usage function to print default flag descriptions when errors or help requests occur
// - parses the arguments slice and returns an 'options' struct containing the parsed values or an error if parsing fails
func parseFlags(args []string, stderr io.Writer) (Options, error) {
	var o Options

	fs := flag.NewFlagSet("Task Tracker", flag.ContinueOnError)
	fs.SetOutput(stderr)

	fs.Usage = func() {
		fs.PrintDefaults()
	}

	fs.StringVar(&o.File, "file", "tasks.json", "A .json file for storing tasks.")
	fs.StringVar(&o.Action, "action", "", "Actions to take: Add, Edit, Delete, List.")
	fs.IntVar(&o.ID, "id", -1, "ID of an existing task. Required when editing or deleting a task from the storage.")
	fs.StringVar(&o.Description, "description", "", "Description of a task. Required when adding new tasks.")
	fs.StringVar(&o.Status, "status", "", "Status of a task. Either: done, todo")

	if err := fs.Parse(args); err != nil {
		return Options{}, fmt.Errorf("Parse flags: %w", err)
	}

	return o, nil
}

// validate()
// - what it needs: a pointer to an 'options' struct
// - checks if the 'add' action was selected and ensures a description was provided, returning an error if missing
// - checks if the 'edit' action was selected, verifies that a valid ID (> 0) was given, and ensures either a description or status is provided
// - checks if the 'delete' action was selected and verifies that a valid ID (> 0) was given
// - returns nil if all validation rules pass successfully
func (o *Options) validate() error {
	action := strings.ToLower(o.Action)
	
	switch action {
		case "add", "edit", "delete", "list":
		default:
			return fmt.Errorf("Supplied action is invalid. Choose only the following: Add, Edit, Delete, List")
	}

	if action == "add" && o.Description == "" {
		return fmt.Errorf("Description of the task is required when adding a new task. Status is default to 'todo' if not supplied.")
	}

	if action == "edit" {
		if o.ID <= 0 {
			return fmt.Errorf("The supplied ID is invalid. IDs should be bigger than '0'.")
		}

		if o.Description == "" && o.Status == "" {
			return fmt.Errorf("Either the description or status should be supplied, else nothing is modified.")
		}
	}

	if action == "delete" && o.ID <= 0 {
		return fmt.Errorf("The supplied ID is invalid. IDs should be bigger than '0'.")
	}

	return nil
}

// loadTasks()
// - what it needs: a string representing the file path
// - checks if a file name was provided, defaulting to "tasks.json" if empty
// - checks if the file exists on disk using 'os.Stat()' and 'os.IsNotExist()'
// - returns an empty task slice and nil error if the file doesn't exist yet
// - reads the file content into a byte slice using 'os.ReadFile()'
// - checks if the file is completely empty and returns an empty slice if true
// - unmarshals the JSON byte slice into a slice of task structs and returns it along with any error encountered
func loadTasks(file string) ([]Task, error) {
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return []Task{}, nil
	}

	fileBytes, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("Read file: %w", err)
	}

	if len(fileBytes) == 0 {
		return []Task{}, nil
	}

	var tasks []Task

	if err := json.Unmarshal(fileBytes, &tasks); err != nil {
		return nil, fmt.Errorf("Unmarshal json: %w", err)
	}

	return tasks, nil
}

// saveTask()
// - what it needs: a string representing the file path and a slice of updated tasks ([]task)
// - checks if the file name was provided, defaulting to "tasks.json" if empty
// - marshals the task slice into pretty-printed JSON bytes using 'json.MarshalIndent()' with indentation
// - writes the formatted JSON bytes back to the disk file using 'os.WriteFile()' with standard file permissions
func saveTask(file string, tasks []Task) error {
	fileBytes, err := json.MarshalIndent(tasks, "", "	")
	if err != nil {
		return fmt.Errorf("Marshal json: %w", err)
	}

	return os.WriteFile(file, fileBytes, 0644)
}

// addTask()
// - what it needs: a file path string, new task description string, and new task status string
// - loads existing tasks from the JSON file by calling 'loadTasks()'
// - calculates a unique new ID: if tasks exist, takes the ID of the last task and adds 1; otherwise defaults to 1
// - checks if the new status is empty, defaulting it to "todo" if true
// - generates a current timestamp string in RFC3339 format for creation and update times
// - constructs a new 'task' struct containing the generated ID, description, status, and timestamps
// - appends the new task to the loaded tasks slice
// - calls 'saveTask()' to persist the updated slice back to the .json file
func addTask(file, description, status string) error {
	tasks, err := loadTasks(file)
	if err != nil {
		return err
	}

	newID := 1

	if len(tasks) > 0 {
		newID = tasks[len(tasks) - 1].ID + 1
	}

	if status == "" {
		status = "todo"
	}

	now := time.Now().Format(time.RFC3339)

	newTask := Task{
		ID:				newID,
		Description:	description,
		Status:			status,
		CreatedAt:		now,
		UpdatedAt:		now,
	}

	tasks = append(tasks, newTask)

	return saveTask(file, tasks)
}

// editTask()
// - what it needs: a file path string, an integer ID of the task to update, a new description string, and a new status string
// - loads existing tasks from the file by calling 'loadTasks()'
// - declares a 'found' boolean variable initialized to false to track if the target task exists
// - loops through the task slice using indices to find the task matching the supplied ID
// - updates the task's description and/or status if new values were provided, and refreshes the 'updatedAt' timestamp
// - sets 'found' to true and breaks out of the loop once the task is modified
// - returns an error if 'found' remains false after the loop (indicating the ID does not exist)
// - calls 'saveTask()' to write the modified task slice back to the .json file
func editTask(file string, id int, newDescription, newStatus string) error {
	tasks, err := loadTasks(file)
	if err != nil {
		return err
	}

	found := false

	for i := range tasks {
		if tasks[i].ID == id {
			if newDescription != "" {
				tasks[i].Description = newDescription
			}

			if newStatus != "" {
				tasks[i].Status = newStatus
			}

			tasks[i].UpdatedAt = time.Now().Format(time.RFC3339)

			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("The supplied ID can't be found in the existing task entries. Please confirm the ID.")
	}

	return saveTask(file, tasks)
}

// deleteTask()
// - what it needs: a file path string and an integer ID of the task to delete
// - loads existing tasks from the file by calling 'loadTasks()'
// - initializes an 'indexToRemove' variable to -1 to track the position of the target task
// - loops through the loaded tasks to find the index matching the supplied ID, setting 'indexToRemove' and breaking out of the loop upon a match
// - checks if 'indexToRemove' is still -1, returning an error if the supplied ID is not found in the existing tasks
// - removes the target task from the slice by appending elements before the index to elements after the index using the spread operator
// - calls 'saveTask()' to write the updated task slice back to the .json file
func deleteTask(file string, id int) error {
	tasks, err := loadTasks(file)
	if err != nil {
		return err
	}

	indexToRemove := -1

	for i, task := range tasks {
		if task.ID == id {
			indexToRemove = i
			break
		}
	}

	if indexToRemove == -1 {
		return fmt.Errorf("The supplied ID can't be found in the existing task entries. Please confirm the ID.")
	}

	tasks = append(tasks[:indexToRemove], tasks[indexToRemove+1:]...)
	return saveTask(file, tasks)
}

// listTasks()
// - what it needs: a file path string and an optional status filter string
// - loads existing tasks from the file by calling 'loadTasks()'
// - checks if the length of the task slice is 0, printing a friendly message and returning nil if no tasks exist
// - prints a formatted header for the task table output
// - loops through each task, skipping tasks whose status does not match the filter status (if a filter is provided) using 'strings.EqualFold()'
// - prints each matching task's ID, status, and description in a structured column layout
// - returns nil upon successful completion
func listTasks(file, filter string) error {
	tasks, err := loadTasks(file)
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks to list.")
		return nil
	}

	fmt.Println("ID | Status      | Description")
	fmt.Println("-" + strings.Repeat("-", 40))
	for _, task := range tasks {
		if filter != "" && !strings.EqualFold(task.Status, filter) {
			continue
		}

		fmt.Printf("%d  | %-11s | %s\n", task.ID, task.Status, task.Description)
	}

	return nil
}

// run()
// - what it needs: command-line arguments slice ([]string) and an error output writer (io.Writer)
// - calls 'parseFlags()' to process command-line arguments into an options struct
// - calls the validation method on the options struct to ensure required arguments are valid
// - checks which action flag was selected (add, edit, delete, or list) using conditional statements
// - executes the corresponding function (addTask, editTask, deleteTask, or listTasks) passing the appropriate parameters
// - returns any error encountered during execution back up to the caller
func run(args []string, stderr io.Writer) error {
	o, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}

	if err := o.validate(); err != nil {
		return err
	}

	switch strings.ToLower(o.Action) {
	case "add":
		return addTask(o.File, o.Description, o.Status)
	case "edit":
		return editTask(o.File, o.ID, o.Description, o.Status)
	case "delete":
		return deleteTask(o.File, o.ID)
	case "list":
		return listTasks(o.File, o.Status)
	}

	return nil
}

// main()
// - what it needs: no parameters (acts as the application entry point)
// - calls the 'run()' function, passing slice arguments starting from index 1 (excluding program name) and standard error output
// - checks if 'run()' returned an error; if so, prints the error message to standard error output and exits the program with a non-zero exit code (1)
func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
