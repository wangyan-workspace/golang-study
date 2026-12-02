package main

import "fmt"

type Number interface {
	int | int64 | float64
}

func Add[T Number](a, b T) T {
	return a + b
}

func main() {
	fmt.Println(Add(1, 2))     // 3
	fmt.Println(Add(2, 2.5))   // 4.5
	fmt.Println(Add(3.5, 4.5)) // 8

	// fmt.Println(Add("1", "2.5")) // 报错了,类型不满足Number
}
