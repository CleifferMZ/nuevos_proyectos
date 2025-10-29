package main

import "fmt"

func main() {
	var numero int
	fmt.Print("ingresa tu edad: ")
	fmt.Scan(&numero)
	for {
		if numero == 18 {
			fmt.Print("puedes ingresar")
			break
		} else {
			fmt.Print("no tienes la edad, ingresa tu nueva edad: ")
			fmt.Scan(&numero)
		}
	}
}
