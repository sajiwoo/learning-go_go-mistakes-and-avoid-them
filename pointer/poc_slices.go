package pointer

import (
	"fmt"
)

func appendInParamSlice(n []string) error {
	fmt.Printf("appendInParamSlice | original slice : %v \n", n)
	fmt.Printf("length : %v \n", len(n))
	fmt.Printf("length : %v \n", cap(n))

	n = append(n, "two")

	fmt.Printf("appendInParamSlice | try to append 'two' : %v \n", n)
	fmt.Printf("length : %v \n", len(n))
	fmt.Printf("length : %v \n", cap(n))

	return nil
}

func PocSlice() {
	names := make([]string, 0, 5)
	names = append(names, "one")

	fmt.Println("Original slice")
	fmt.Printf("length : %v \n", len(names))
	fmt.Printf("length : %v \n", cap(names))

	appendInParamSlice(names)

	fmt.Println("Final slice")
	fmt.Printf("length : %v \n", len(names))
	fmt.Printf("length : %v \n", cap(names))

	fmt.Printf("original slice : %v", names)
}
