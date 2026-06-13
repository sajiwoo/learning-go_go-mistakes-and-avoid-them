package pointer

import (
	"fmt"
)

// in simple term, struct can't be implicitely nil, it's always initialize with the respectvice zero value
func createPerson() *Person {
	if true {
		return nil
	}
	return &Person{
		Name: "bagus",
		Age:  29,
	}
}

type Person struct {
	Name string
	Age  int
}

func (p Person) Adder(age int) int {
	return p.Age + age
}

func (p *Person) SafeGreet() {
	if p == nil {
		return
	}
	fmt.Printf("SafeGreet | hello my name : %s ", p.Name)
	fmt.Println("")
}

func (p Person) PlainGreet() {
	fmt.Printf("PlainGreet | hello my name is : %s", p.Name)
	fmt.Println("")
}

func PocNil() {
	var p Person

	// value type never can be nil
	// fmt.Printf("is Person nil : %v", p == nil)
	p.SafeGreet()

	// assign func into myAge, nyehehehe
	myAge := p.Adder

	fmt.Printf("my age is : %v", myAge(29))
	fmt.Println("")

	var pointerPerson *Person
	fmt.Println(pointerPerson == nil)
}
