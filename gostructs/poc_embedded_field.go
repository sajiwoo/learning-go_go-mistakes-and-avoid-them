package gostructs

import (
	"fmt"
)

type Inner struct {
	A int
}

func (i Inner) String() {
	fmt.Printf("Inner your value is : %d \n", i.A)
}

type Outer struct {
	Inner
	X int
}

func (o Outer) ToString() {
	fmt.Printf("Outer | your value is : %d", o.X)
}

func PocNestedMethodReceiver() {
	val := Outer{
		Inner: Inner{
			A: 10,
		},
		X: 1,
	}
	val.String()
}
