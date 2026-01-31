package main

import "fmt"

func factorial(num int) int {
	if num == 1 {
		return 1
	} else {
		return num * factorial(num-1)
	}
}

func totalSum(num int) int {
	if num == 1 {
		return 1
	} else {
		return num + totalSum(num-1)
	}

}

func main() {
	var number int
	fmt.Println("Digite o número para o fatorial:")
	fmt.Scan(&number)
	fmt.Printf("O fatorial de %d é %d\n", number, factorial(number))
}
