package main

import (
	"fmt"
	"reflect"
)

type myInt int
type Person struct {
	Name string
	Age int
}

// 反射获取任意变量的类型
func reflectFn(x interface{}) {
	v := reflect.TypeOf(x)
	fmt.Println(v)
}

func main() {
	a := 10 
	b := 23.3
	c := true
	d := "hello"
	reflectFn(a) // int
	reflectFn(b) // float64
	reflectFn(c) // bool
	reflectFn(d) // string

	var e myInt = 56
	var f = Person{
		Name: "张三",
		Age: 18,
	}
	reflectFn(e) // main.myInt
	reflectFn(f) // main.Person

	var g = 78
	reflectFn(&g) // *int
}