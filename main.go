package main
import (
"bufio"
"fmt"
"os"
"strconv"
"strings"
"github.com/tileshovalim/assignment1/bank"
"github.com/tileshovalim/assignment1/company"
"github.com/tileshovalim/assignment1/library"
"github.com/tileshovalim/assignment1/shapes"
)
func main() {
reader := bufio.NewReader(os.Stdin)
lib := library.NewLibrary()
comp := company.NewCompany()
acc := bank.NewBankAccount("KZ001", "User")
for {
fmt.Println("\n1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
fmt.Print("> ")
choice := readLine(reader)
switch choice {
case "1":
runLibraryMenu(reader, lib)
case "2":
runShapesDemo()
case "3":
runCompanyDemo(comp)
case "4":
runBankMenu(reader, acc)
case "0":
return
default:
fmt.Println("Invalid option")
}
}
}
func runLibraryMenu(reader *bufio.Reader, lib *library.Library) {
for {
fmt.Println("\nLibrary")
fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
fmt.Print("> ")
switch readLine(reader) {
case "1":
fmt.Print("ID: ")
id := readLine(reader)
fmt.Print("Title: ")
title := readLine(reader)
fmt.Print("Author: ")
author := readLine(reader)
if err := lib.AddBook(library.Book{ID: id, Title: title, Author: author}); err != nil {
fmt.Println("Error:", err)
} else {
fmt.Println("Book added.")
}
case "2":
fmt.Print("ID: ")
id := readLine(reader)
if err := lib.BorrowBook(id); err != nil {
fmt.Println("Error:", err)
} else {
fmt.Println("Book borrowed.")
}
case "3":
fmt.Print("ID: ")
id := readLine(reader)
if err := lib.ReturnBook(id); err != nil {
fmt.Println("Error:", err)
} else {
fmt.Println("Book returned.")
}
case "4":
books := lib.ListAvailableBooks()
if len(books) == 0 {
fmt.Println("No available books.")
} else {
for _, b := range books {
fmt.Printf("%s: %s (%s)\n", b.ID, b.Title, b.Author)
}
}
case "0":
return
default:
fmt.Println("Invalid option")
}
}
}
func runShapesDemo() {
list := []shapes.Shape{
shapes.Rectangle{Width: 3, Height: 4},
shapes.Circle{Radius: 1},
shapes.Square{Side: 2},
shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
}
for _, s := range list {
fmt.Printf("%T\narea: %.2f\nperimeter: %.2f\n\n", s, s.Area(), s.Perimeter())
}
}
func runCompanyDemo(comp *company.Company) {
_ = comp.AddEmployee(1, company.FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 3000})
_ = comp.AddEmployee(2, company.PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 25, HoursWorked: 80})
comp.ListEmployees()
}
func runBankMenu(reader *bufio.Reader, acc *bank.BankAccount) {
for {
fmt.Println("\nBank")
fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back")
fmt.Print("> ")
switch readLine(reader) {
case "1":
fmt.Print("Amount: ")
amount, err := strconv.ParseFloat(readLine(reader), 64)
if err != nil {
fmt.Println("Error: invalid amount")
continue
}
if err := acc.Deposit(amount); err != nil {
fmt.Println("Error:", err)
} else {
fmt.Println("Deposited.")
}
case "2":
fmt.Print("Amount: ")
amount, err := strconv.ParseFloat(readLine(reader), 64)
if err != nil {
fmt.Println("Error: invalid amount")
continue
}
if err := acc.Withdraw(amount); err != nil {
fmt.Println("Error:", err)
} else {
fmt.Println("Withdrawn.")
}
case "3":
fmt.Printf("Balance: %.2f\n", acc.GetBalance())
case "4":
txs := acc.Transactions()
if len(txs) == 0 {
fmt.Println("No transactions.")
} else {
for _, t := range txs {
fmt.Println(t)
}
}
case "0":
return
default:
fmt.Println("Invalid option")
}
}
}
func readLine(reader *bufio.Reader) string {
text, _ := reader.ReadString('\n')
return strings.TrimSpace(text)
}
