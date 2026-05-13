package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Race condition - LearnCodeonline.in")

	wg := &sync.WaitGroup{}
	mut := &sync.RWMutex{}

	var score = []int{0}

	wg.Add(3)
	go func(wg *sync.WaitGroup, m *sync.RWMutex) {
		fmt.Println("One R")
		mut.Lock()
		score = append(score, 1)
		mut.Unlock()
		wg.Done()
	}(wg, mut)
	//wg.Add(1)
	go func(wg *sync.WaitGroup, m *sync.RWMutex) {
		fmt.Println("Two R")
		mut.Lock()
		score = append(score, 2)
		mut.Unlock()
		wg.Done()
	}(wg, mut)
	go func(wg *sync.WaitGroup, m *sync.RWMutex) {
		fmt.Println("Three R")
		mut.Lock()
		score = append(score, 3)
		mut.Unlock()
		wg.Done()
	}(wg, mut)
	go func(wg *sync.WaitGroup, m *sync.RWMutex) {
		fmt.Println("Three R")
		mut.RLock()
		fmt.Println(score)
		mut.RUnlock()
		wg.Done()
	}(wg, mut)

	wg.Wait()
	fmt.Println(score)
}

//In the provided code, we have a slice called 'score' that is shared among multiple goroutines. 
//Each goroutine is trying to append a value to the 'score' slice concurrently. 
//This can lead to a race condition, where the outcome depends on the timing of the goroutines' execution. To prevent this, we use a mutex (mut) to ensure that only one goroutine can modify the 'score' slice at a time. 
//The mutex is locked before modifying the slice and unlocked afterward, ensuring that the operations on the shared resource are thread-safe.	

//we use *sync.WaitGroup to wait for all goroutines to finish their tasks before the main function exits.
//The WaitGroup is used to keep track of the number of goroutines that are running and to block the main function until all goroutines have completed their work.

