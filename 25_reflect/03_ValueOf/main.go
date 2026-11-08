package main

import (
	"fmt"
	"reflect"
)

func reflectValue(x interface{}) {
	// var num = 10 + x // mismatched types int and interface{}
	// fmt.Println(num)

	// 类型断言,可以解决上面的问题
	// b, _ := x.(int)
	// var sum = 10 + b
	// fmt.Println(sum) // 22

	// 反射来实现这个功能
	v := reflect.ValueOf(x)
	var m = v.Int() + 12
	fmt.Println(m) // 24
}

func main() {
	var a = 12
	reflectValue(a)
}