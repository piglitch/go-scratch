package useStruct

type Person struct {
	Name string
	Age int
}

func ReturnPerson(age int, name string ) Person {
	person := Person{
		Age: age,
		Name: name,
	}	
	return person
}
