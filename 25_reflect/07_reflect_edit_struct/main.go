package main

import (
	"fmt"
	"reflect"
)

// student 结构体
type Student struct {
	Name string `json:"name"`
	Age int `json:"age"`
	Score int `json:"score"`
}

func (s Student) GetInfo() string {
	var str = fmt.Sprintf("姓名:%v 年龄:%v 成绩:%v", s.Name, s.Age, s.Score)
	return str
}

func reflectChangeStruct(s interface{}) {
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	if t.Kind() != reflect.Ptr {
		fmt.Println("传入的参数不是结构体指针类型")
		return
	} else if t.Elem().Kind() != reflect.Struct {
		fmt.Println("传入的参数不是结构体类型")
		return
	}

	//修改结构体属性的值（要用值变量 Value，不能用类型变量 Type）
	name := v.Elem().FieldByName("Name")
	name.SetString("李四")

	age := v.Elem().FieldByName("Age")
	age.SetInt(22)
}

func main() {
	stu1 := Student{
		Name: "张三",
		Age: 18,
		Score: 99,
	}

	reflectChangeStruct(&stu1)

	fmt.Printf("%#v \n", stu1) // main.Student{Name:"李四", Age:22, Score:99} 
}