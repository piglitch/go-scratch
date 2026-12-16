package useStruct

import "fmt"

type Person struct {
	Name string
	Age int
	SalaryPerHour int
	WorkHours int
}

func (p *Person) Bio() string {
	return p.Name + " is " + fmt.Sprintf("%d", p.Age) + " years old."
}

func (p *Person) Salary() int {
	return p.SalaryPerHour * p.WorkHours
}

func ReturnPerson(age int, name string, salaryPerHour int, workHours int) Person {
	person := Person{
		Age: age,
		Name: name,
		SalaryPerHour: salaryPerHour,
		WorkHours: workHours,
	}
	return person
}
