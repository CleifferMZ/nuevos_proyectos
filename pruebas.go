package main

import "fmt"

func main() {
	var nombre string
	fmt.Print("cual es tu nombre: ")
	fmt.Scan(&nombre)
	fmt.Printf("hola %s como estas", nombre)
}
