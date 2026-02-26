package main

import (
	"fmt"
	"sync"
	"time"
)

var counter = 0
var mutex sync.Mutex

func increment() {
	mutex.Lock()
	counter++
	mutex.Unlock()
}
func handleRequest(id int) {
	fmt.Println("Handling Request ", id)
}
func main() {
	for i := 0; i < 1000; i++ {
		go increment()
	}
	time.Sleep(time.Second)
	fmt.Println("Final Counter ", counter)
}
