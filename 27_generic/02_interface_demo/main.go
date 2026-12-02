package main

import "fmt"

func getDataInterface(value interface{}) interface{} {
	return value
}

func main() {
	// 使用特定类型的函数
	str := getDataInterface("Hello, World!")
	fmt.Println(str) // Hello, World!

	// 类型断言
	s, _ := str.(string)
	// 输出s的长度
	fmt.Println(len(s)) // 13

	num := getDataInterface(123)
	fmt.Println(num) // 123

	b := getDataInterface(true)
	fmt.Println(b)
}
