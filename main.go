package main

import "fmt"

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func(){
		ch1 <- 42
	}()

	go func(){
		ch2 <- 27
	}()

	msg := <-ch1 + <-ch2
	fmt.Println(msg)
}
