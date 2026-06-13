package gointerface

import "fmt"

type Mango struct {
	Color string
}

// here we go, if we aren't used the 'Mango' at all the function is work fine (but then why do we create a 'method' in concrete type but we aren't using any value of its type, right ?), but if we use it, it will panic, and since it is a 'Value Receiver' we can't handle nil possibility here
func (m Mango) Describe() {
	// fmt.Printf("I'm a fruit and my color is : %s", m.Color)
	fmt.Printf("I'm a fruit and my color is : yellow, maybe")
}

type Fruit interface {
	Describe()
}

func PocInterface() {
	// causing panic runtime
	// var fruit Fruit
	// fruit.Describe()

	// this fruit is non-nil, but it also cause a panic, because the value is nil, and the Describe implementation on the concrete type isn't handle nil possibility
	// var mango *Manggo = nil
	// var fruit Fruit = mango
	// fmt.Printf("is fruit nil : %v", fruit == nil)

	manggo := &Mango{
		Color: "Yellow",
	}
	var fruit Fruit = manggo
	fruit.Describe()
}
