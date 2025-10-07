// Работа нескольких воркеров
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// worker читает числа из канала и выводит их
func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for x := range jobs {
		fmt.Printf("[worker %d] got %d\n", id, x)
	}
	fmt.Printf("[worker %d] exit\n", id)
}

func main() {
	// Флаг для количества воркеров
	n := flag.Int("workers", 4, "number of workers")
	flag.Parse()

	if *n <= 0 {
		fmt.Fprintln(os.Stderr, "workers must be > 0")
		os.Exit(1)
	}

	jobs := make(chan int)
	var wg sync.WaitGroup

	// Запускаем nное кол-во воркеров
	wg.Add(*n)
	for i := 1; i <= *n; i++ {
		go worker(i, jobs, &wg)
	}

	// Ловим Ctrl+C для завершения
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Писатель в канал
	go func() {
		t := time.NewTicker(200 * time.Millisecond)
		defer t.Stop()

		val := 0
		for range t.C {
			val++
			jobs <- val
		}
	}()

	// Ожидание сигнала прерывания
	<-stop
	fmt.Println("\nstopping… closing channel")
	close(jobs)
	wg.Wait()
	fmt.Println("done")
}
