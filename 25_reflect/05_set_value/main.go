package main

import (
	"fmt"
	"reflect"
)

func reflectSetValue(x interface{}) {
	// *x = 120 // invalid operation: cannot indirect x (variable of type interface{})

	// 尝试使用类型断言
	// b, _ := x.(int64)
	// *b = 120 // invalid operation: cannot indirect b (variable of type int64)

	// 反射来实现这个功能
	v := reflect.ValueOf(x)
	fmt.Println(v.Kind()) // ptr
	fmt.Println(v.Elem().Kind()) // int64

	if v.Elem().Kind() == reflect.Int64 {
		v.Elem().SetInt(120)
	} else if v.Elem().Kind() == reflect.String {
		v.Elem().SetString("hello,world")
	}
}

func main() {
	var a int64 = 100
	reflectSetValue(&a)
	fmt.Println(a) // 120

	var b string = "hello"
	reflectSetValue(&b)
	fmt.Println(b)
}