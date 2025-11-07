package main

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"time"
)

type Tarea struct {
	id        int
	prioridad int        // 1 = alta, 3 = baja
	duracion  time.Duration
}

// Ejecuta una tarea y envia resultado por canal
func ejecutarTarea(t Tarea, resultados chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(t.duracion)
	resultados <- fmt.Sprintf("Tarea %d finalizada. Prioridad %d", t.id, t.prioridad)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// Lista de tareas
	tareas := []Tarea{
		{1, 2, time.Duration(rand.Intn(1000)+500) * time.Millisecond},
		{2, 1, time.Duration(rand.Intn(1000)+500) * time.Millisecond},
		{3, 3, time.Duration(rand.Intn(1000)+500) * time.Millisecond},
		{4, 1, time.Duration(rand.Intn(1000)+500) * time.Millisecond},
		{5, 2, time.Duration(rand.Intn(1000)+500) * time.Millisecond},
	}

	// Ordenamos por prioridad (primero prioridad 1)
	sort.Slice(tareas, func(i, j int) bool {
		return tareas[i].prioridad < tareas[j].prioridad
	})

	tareasChan := make(chan Tarea)
	resultados := make(chan string)
	var wg sync.WaitGroup

	// Lanzar workers (3 workers)
	for i := 0; i < 3; i++ {
		go func() {
			for t := range tareasChan {
				ejecutarTarea(t, resultados, &wg)
			}
		}()
	}

	// Goroutine planificadora
	go func() {
		for _, t := range tareas {
			wg.Add(1)
			tareasChan <- t
		}
		close(tareasChan)
	}()

	// Goroutine que cierra resultados cuando todo termina
	go func() {
		wg.Wait()
		close(resultados)
	}()

	// Mostrar resultados a medida que llegan
	for r := range resultados {
		fmt.Println(r)
	}

	fmt.Println("Todas las tareas han sido completadas.")
}
