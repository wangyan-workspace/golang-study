package main

import "fmt"

func getStringData(value string) string {
	return value
}

func getIntData(value int) int {
	return value
}

func getBoolData(value bool) bool {
	return value
}

func main() {
	// 使用特定类型的函数
	str := getStringData("Hello, World!")
	fmt.Println(str) // Hello, World!

	num := getIntData(123)
	fmt.Println(num) // 123

	b := getBoolData(true)
	fmt.Println(b)
}
