package main

import (
	"fmt"
	"reflect"
)

func reflectValue(x interface{}) {
	v := reflect.ValueOf(x)
	// v.Kind() 
	kind := v.Kind()

	switch kind {
	case reflect.Int64:
		fmt.Printf("int类型的原始值%v,计算后的值是%v \n", v.Int(), v.Int() + 12)
	case reflect.Float32:
		fmt.Printf("float32类型的原始值%v \n", v.Float())
	case reflect.Float64:
		fmt.Printf("float64类型的原始值%v \n", v.Float())
	case reflect.String:
		fmt.Printf("string类型的原始值%v \n", v.String())
	default:
		fmt.Printf("不支持的类型%v \n", kind)
	}
}

func main() {
	var a int64 = 100
	var b float32 = 12.3
	var c string = "hello"
	reflectValue(a) // int类型的原始值100,计算后的值是112 
	reflectValue(b) // float32类型的原始值12.300000190734863 
	reflectValue(c) // string类型的原始值hello 
}