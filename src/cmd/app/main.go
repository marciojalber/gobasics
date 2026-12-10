// Package main provides the startpoint to execute the application.
package main

import "fmt"

// Main function
func main() {
	strs := [4]string{"Márcio", "Felipe", "João"}
	sub := strs[1:4]
	fmt.Println(sub)
	strs[1] = "Maria"
	fmt.Println(sub)
	sub = append(sub, "Teodoro")
	strs[1] = "Mariana"
	fmt.Println(sub)
	fmt.Println("Teste")
}
