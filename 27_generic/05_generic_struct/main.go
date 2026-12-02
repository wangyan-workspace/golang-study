package main

import "fmt"

type Container[T any] struct {
	value T
}

func (c *Container[T]) Set(value T) {
	c.value = value
}

func (c *Container[T]) Get() T {
	return c.value
}

func main() {
	intContainer := Container[int]{}
	intContainer.Set(10)
	fmt.Println("int value:", intContainer.Get()) // int value: 10

	stringContainer := Container[string]{}
	stringContainer.Set("this is str")
	fmt.Println("string value:", stringContainer.Get()) // string value: this is str

	boolContainer := Container[bool]{}
	boolContainer.Set(true)
	fmt.Println("bool value:", boolContainer.Get()) // bool value: true
}
