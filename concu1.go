package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {

	var wg sync.WaitGroup

	// Tarea 1: imprimir numeros del 1 al 5
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			fmt.Println("Numero:", i)
			time.Sleep(300 * time.Millisecond)
		}
	}()

	// Tarea 2: imprimir letras A - E
	wg.Add(1)
	go func() {
		defer wg.Done()
		letras := []string{"A", "B", "C", "D", "E"}
		for _, l := range letras {
			fmt.Println("Letra:", l)
			time.Sleep(450 * time.Millisecond)
		}
	}()

	// Tarea 3: mostrar mensaje cada segundo
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			fmt.Println("Procesando...")
			time.Sleep(1 * time.Second)
		}
	}()

	wg.Wait()
	fmt.Println("Fin del programa principal")
}
