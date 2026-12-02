package main

import "fmt"

func getData[T any](value T) T {
	return value
}

func main() {
	// 使用特定类型的函数
	str := getData("Hello, World!")
	fmt.Println(str) // Hello, World!

	num := getData(123)
	fmt.Println(num) // 123

	b := getData(true)
	fmt.Println(b)
}
