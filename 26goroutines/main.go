package main

import (
	"fmt"
	"net/http"
	"sync"
)

var signals = []string{"test"}

var wg sync.WaitGroup //pointer
var mut sync.Mutex    // pointer

func main() {
	// go greeter("Hello")
	// greeter("world")
	websitelist := []string{
		"https://lco.dev",
		"https://go.dev",
		"https://google.com",
		"https://fb.com",
		"https://github.com",
	}

	for _, web := range websitelist {
		go getStatusCode(web)
		wg.Add(1)
	}

	wg.Wait()
	fmt.Println(signals)
}

// func greeter(s string) {
// 	for i := 0; i < 6; i++ {
// 		time.Sleep(3 * time.Millisecond)
// 		fmt.Println(s)
// 	}
// }

func getStatusCode(endpoint string) {
	defer wg.Done()

	res, err := http.Get(endpoint)

	if err != nil {
		fmt.Println("OOPS in endpoint")
	} else {
		mut.Lock()
		signals = append(signals, endpoint)
		mut.Unlock()

		fmt.Printf("%d status code for %s\n", res.StatusCode, endpoint)

	}
}

//goroutines are lightweight threads managed by the Go runtime. They allow you to run functions concurrently, making it easier to perform tasks that can be done in parallel, such as handling multiple web requests or performing computations simultaneously. In the provided code, goroutines are used to fetch the status codes of multiple websites concurrently, improving efficiency and performance.

//mutex is a synchronization primitive used to protect shared resources from concurrent access. In the provided code, the mutex is used to ensure that only one goroutine can modify the shared 'signals' slice at a

//Instead of many goroutines fighting over the same memory, let goroutines exchange messages and keep ownership clear.

//wb.wait() is used to block the main goroutine until all the other goroutines have completed their tasks. In the provided code, it ensures that the main function waits for all the status code fetching goroutines to finish before proceeding to print the 'signals' slice. This is crucial to prevent the main function from exiting prematurely while the other goroutines are still running.

