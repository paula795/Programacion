package main

import "fmt"

func maximo(numeros []int, canal chan int) {
	max := numeros[0]

	for i := 0; i < len(numeros); i++ {
		if numeros[i] > max {
			max = numeros[i]
		}
	}

	canal <- max
}

func producto(numeros []int, canal chan int) {
	resultado := 1

	for i := 0; i < len(numeros); i++ {
		resultado = resultado * numeros[i]
	}

	canal <- resultado
}

func pares(numeros []int, canal chan int) {
	contador := 0

	for i := 0; i < len(numeros); i++ {
		if numeros[i]%2 == 0 {
			contador++
		}
	}

	canal <- contador
}

func main() {
	var cantidad int

	fmt.Print("Ingrese la cantidad de numeros: ")
	fmt.Scan(&cantidad)

	if cantidad <= 0 {
		fmt.Println("Ingrese una cantidad mayor que cero.")
		return
	}

	numeros := make([]int, cantidad)

	for i := 0; i < cantidad; i++ {
		fmt.Print("Ingrese un numero: ")
		fmt.Scan(&numeros[i])
	}

	canal1 := make(chan int)
	canal2 := make(chan int)
	canal3 := make(chan int)

	go maximo(numeros, canal1)
	go producto(numeros, canal2)
	go pares(numeros, canal3)

	resultadoMax := <-canal1
	resultadoProducto := <-canal2
	resultadoPares := <-canal3

	fmt.Println("\n--- RESULTADOS ---")
	fmt.Println("Numeros:", numeros)
	fmt.Println("Maximo:", resultadoMax)
	fmt.Println("Producto:", resultadoProducto)
	fmt.Println("Cantidad de pares:", resultadoPares)
}
