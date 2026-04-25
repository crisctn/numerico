package main

import "fmt"

const total = 100

func main() {
	//Desafio 1: imprimir números múltiplos de 3 no intervalo de 1 a 100
	fmt.Println("-----Desafio 1: Imprimir números múltiplos de 3. No intervalo de 1 a 100-----")
	for i := 1; i <= total; i++ {
		if i%3 == 0 {
			fmt.Println(i)
		}
	}

	fmt.Println("")

	//Desafio 2: imprimir a palavra Ping caso o número seja múltiplo de 3, Pong caso seja múltiplo de 5 e PingPong caso seja múltiplo de ambos
	fmt.Println("-----Desafio 2: Imprimir Ping se múltiplo de 3, Pang se múltiplo de 5 e PingPang se múltiplo de ambos. No intervalo de 1 a 100-----")
	for i := 1; i <= total; i++ {
		if i%3 == 0 && i%5 == 0 {
			fmt.Println("PingPang")
		} else if i%3 == 0 {
			fmt.Println("Ping")
		} else if i%5 == 0 {
			fmt.Println("Pang")
		} else {
			fmt.Println(i)
		}
	}
}
