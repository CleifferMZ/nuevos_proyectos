package main

import "fmt"

func main() {
	var nombre string
	var i int
	var numero int
	fmt.Print("ingresa tu nombre: ")
	fmt.Scan(&nombre)

	for {
		if nombre == "cley" {
			fmt.Print("ingresa un numero: ")
			fmt.Scan(&numero)
			fmt.Printf("hola %s la table del numero %d es \n", nombre, numero)
			for i = 1; i < 11; i++ {
				fmt.Printf("%d X %d = %d \n", numero, i, numero*i)
			}
			break
		} else {
			fmt.Print("ingresa tu nombre de nuevo: ")
			fmt.Scan(&nombre)
		}
	}

}
