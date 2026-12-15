package main

import (
	"fmt"
	"go-scratch/helpers"
)

func main() {
	chAge1 := make(chan int)
	chAge2 := make(chan int)

	chName1 := make(chan string)
	chName2 := make(chan string)

	person1 := make(chan useStruct.Person)
	person2 := make(chan useStruct.Person)

	go func(){
		person1 <- useStruct.ReturnPerson(<-chAge1, <-chName1)
	}()

	go func(){
		person2 <- useStruct.ReturnPerson(<-chAge2, <-chName2)
	}()

	chAge1 <- 42
	chName1 <- "Flip"
	
	chAge2 <- 27
	chName2 <- "Krip"
	
	p1 := <-person1
	p2 := <-person2 
	fmt.Printf("Person 1's name is %s and is %d years old.\nPerson 2's name is %s and is %d years old.", p1.Name, p1.Age, p2.Name, p2.Age)
}
