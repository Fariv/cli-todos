package main

import "fmt"
import "bufio"
import "os"
import "time"
import "strings"
import "strconv"

type Todo struct {
	ID int
	Title string
	Description *string
	IsCompleted bool
	CreatedAt string
	ModifiedAt *string
}

type TodoList struct {
	Todos []Todo
}

var ListOfTodos TodoList

func addTodo(title string, description *string) Todo {
	// Logic to add a new todo item
	var newtodo Todo
	newtodo = Todo {
		ID: generateID(),
		Title: title,
		Description: description,
		IsCompleted: false,
		CreatedAt: getCurrentTime(),
		ModifiedAt: nil,
	}

	ListOfTodos.Todos = append(ListOfTodos.Todos, newtodo)
	
	return newtodo
}

func generateID() int {
	list := ListOfTodos.Todos
	return len(list) + 1
}

func getCurrentTime() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func main () {

	runCLI()
}

func runCLI() {
	clireader := bufio.NewReader(os.Stdin)

	for {
		showTodos()

		fmt.Println("\nChoose an option:")
		fmt.Println(Green + "(A) Add a new todo" + Reset)
		fmt.Println(Blue + "(C) Complete a todo" + Reset)
		fmt.Println(Red + "(D) Delete a todo" + Reset)
		fmt.Println(Reset + "(Q) Quit")

		chosenOpt, _ := clireader.ReadString('\n')
		chosenOpt = strings.TrimSpace(strings.ToUpper(chosenOpt))


		switch chosenOpt[0] {
		case 'A': 
			addNewTodo(clireader)
		case 'C':
			completeTodo(clireader)
		case 'D':
			deleteTodo(clireader)
		case 'Q':
			fmt.Println("Good bye! :)")
			return
		default: 
			fmt.Println("You might have lose your way in the keyboard, try again!")
		}
	}
}

func addNewTodo(clireader *bufio.Reader) {
	fmt.Println("Enter the title:")
	title, err := clireader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading title:", err)
		return
	}
	title = strings.TrimSpace(title)
	
	fmt.Println("Enter the description:")
	desc, err := clireader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading description:", err)
		return
	}

	desc = strings.TrimSpace(desc)

	addTodo(title, &desc)

	fmt.Println("New Todo added successfully!")
}

func showTodos() {
	fmt.Println("\n------------- Todos List -------------")
	if (len(ListOfTodos.Todos) == 0) {
		fmt.Println("Get out of your comfortzone, Add some TODOS!! There's no TODO!")
		return
	}

	for index, eachTodo := range ListOfTodos.Todos {
		desc := deRefString(eachTodo.Description)
		status := " "
		if eachTodo.IsCompleted {
			status = Green + "✓" + Reset
		}
		fmt.Printf("%d. %s [%s]\n - %s - %s\n", index + 1, eachTodo.Title, status, desc, eachTodo.CreatedAt)
	}
}

func deleteTodo(clireader *bufio.Reader) {
	var id int
	fmt.Println("Enter the ID of the todo to delete:")
	input, _ := clireader.ReadString('\n')
	id, _ = strconv.Atoi(strings.TrimSpace(input))

	index := id - 1

	if (index < 0 || index > len(ListOfTodos.Todos)-1) {
		fmt.Println("Invalid ID. Please try again.")
		return
	}
	ListOfTodos.Todos = append(
		ListOfTodos.Todos[:index],
		ListOfTodos.Todos[index+1:]...,
	)

	fmt.Println("Todo deleted successfully!")
}

func completeTodo(clireader *bufio.Reader) {
	var id int
	fmt.Println("Enter the ID of the todo to mark as completed:")
	input, _ := clireader.ReadString('\n')
	id, _ = strconv.Atoi(strings.TrimSpace(input))

	index := id - 1

	if (index < 0 || index > len(ListOfTodos.Todos)-1) {
		fmt.Println("Invalid ID. Please try again.")
		return
	}

	ListOfTodos.Todos[index].IsCompleted = true
	ListOfTodos.Todos[index].ModifiedAt = strPtr(getCurrentTime())
	fmt.Println("Todo marked as completed successfully!")
}

func strPtr(s string) *string {
    return &s
}

func deRefString(str *string) string {
	if str == nil {
		return ""
	}

	return *str
}

const (
	Green = "\033[32m"
	Red   = "\033[31m"
	Blue  = "\033[34m"
	Reset = "\033[0m"
)