package main

import (
	"fmt"
	"go-scratch/helpers"
)

type details interface {
	Bio() string
	Salary() int
}

func getDetails (d details) {
		fmt.Println(d.Bio())
		fmt.Println("Salary: ", d.Salary())
	}

func main() {
	chAge1 := make(chan int)
	chAge2 := make(chan int)

	chName1 := make(chan string)
	chName2 := make(chan string)

	person1 := make(chan useStruct.Person)
	person2 := make(chan useStruct.Person)

	go func(){
		person1 <- useStruct.ReturnPerson(<-chAge1, <-chName1, 50, 40)
	}()

	go func(){
		person2 <- useStruct.ReturnPerson(<-chAge2, <-chName2, 60, 35)
	}()

	chAge1 <- 42
	chName1 <- "Flip"

	chAge2 <- 27
	chName2 <- "Krip"

	p1 := <-person1
	p2 := <-person2 

	s := '$'
	fmt.Println(s)
	fmt.Printf("Unicode %U for %s\n", s, string(s))
	fmt.Println(p1.Bio())
	fmt.Println(p2.Bio())
	getDetails(&p1)
	getDetails(&p2)
}
