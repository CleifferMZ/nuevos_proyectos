package main

import "fmt"

func main() {
	var nombre string
	fmt.Print("hola mundo")
	fmt.Println("cual es tu nombre :")
	fmt.Scan(&nombre)
	fmt.Printf("tu nombre es %s", nombre)
}
