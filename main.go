package main

import "fmt"

func printHello(){
	fmt.Println("Hello from GoRoutine")
}
func main() {
	printHello()
	fmt.Println("Main function Running")\
	time.Sleep(time.Second)
}
