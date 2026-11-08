package main

import (
	"fmt"
	"reflect"
)

// student 结构体
type Student struct {
	Name string `json:"name" form:"username"`
	Age int `json:"age"`
	Score int `json:"score"`
}

func (s Student) GetInfo() string {
	var str = fmt.Sprintf("姓名:%v 年龄:%v 成绩:%v", s.Name, s.Age, s.Score)
	return str
}

func (s *Student) SetInfo(name string, age int, score int) {
	s.Name = name
	s.Age = age
	s.Score = score
}

func (s Student) Print() {
	fmt.Println("这是一个打印方法..")
}

// 打印字段
func printStructField(s interface{}) {
	//判断参数是不是结构体类型
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	if t.Kind() != reflect.Struct && t.Elem().Kind() != reflect.Struct {
		fmt.Println("传入的参数不是结构体类型")
		return
	}

	//1、通过类型变量里面的Field可以获取结构体的字段
	field0 := t.Field(0)
	fmt.Printf("%#v \n", field0) // reflect.StructField{Name:"Name", PkgPath:"", Type:(*reflect.rtype)(0x102660ee0), Tag:"json:\"name\" form:\"username\"", Offset:0x0, Index:[]int{0}, Anonymous:false} 
	fmt.Println("字段名称：", field0.Name) // 字段名称： Name
	fmt.Println("字段类型：", field0.Type) // 字段类型： string
	fmt.Println("字段Tag:", field0.Tag.Get("json")) // 字段Tag: name
	fmt.Println("字段Tag:", field0.Tag.Get("form")) // 字段Tag: username

	// 2、通过类型变量里面的FieldByName可以获取结构体的字段 
	fmt.Println("--------------------------------")
	field1, ok := t.FieldByName("Age")
	if ok {
		fmt.Println("字段名称：", field1.Name) // 字段名称： Age
		fmt.Println("字段类型：", field1.Type) // 字段类型： int
		fmt.Println("字段Tag:", field1.Tag.Get("json")) // 字段Tag: age
	}
	
	//3、通过类型变量里面的NumField获取到该结构体有几个字段
	fmt.Println("--------------------------------")
	var fieldCount = t.NumField()
	fmt.Println("结构体有", fieldCount, "个属性") // 结构体有 3 个属性

	// 4、通过值变量获取结构体属性对应的值
	fmt.Println("--------------------------------")
	fmt.Println(v.FieldByName("Name")) // 张三
	fmt.Println(v.FieldByName("Age")) // 18

	/*
		属性名称:Name 属性值:张三 属性类型:string 属性Tag:name
		属性名称:Age 属性值:18 属性类型:int 属性Tag:age
		属性名称:Score 属性值:99 属性类型:int 属性Tag:score
	*/
	for i := 0; i < fieldCount; i++ {
		fmt.Printf("属性名称:%v 属性值:%v 属性类型:%v 属性Tag:%v\n", t.Field(i).Name, v.Field(i), t.Field(i).Type, t.Field(i).Tag.Get("json"))
	}
}

// 打印执行方法
func printStructFn(s interface{}) {
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	if t.Kind() != reflect.Struct && t.Elem().Kind() != reflect.Struct {
		fmt.Println("传入的参数不是结构体类型")
		return
	}

	//1、通过类型变量里面的Method可以获取结构体的方法
	method0 := t.Method(0) // 和结构体方法的顺序没有关系，和结构体方法的ASCII有关系
	fmt.Println(method0.Name) // GetInfo
	fmt.Println(method0.Type) // func(main.Student) string

	fmt.Println("--------------------------------")

	//2、通过类型变量获取这个结构体有多少个方法
	method1, ok := t.MethodByName("Print")
	if ok {
		fmt.Println(method1.Name) // Print
		fmt.Println(method1.Type) // func(main.Student)
	}

	fmt.Println("--------------------------------")

	//3、通过《值变量》执行方法 （注意需要使用值变量，并且要注意参数） v.Method(0).Call(nil) 或者v.MethodByName("Print").Call(nil)
	// v.Method(1).Call(nil)
	v.MethodByName("Print").Call(nil) // 这是一个打印方法..

	info1 := v.MethodByName("GetInfo").Call(nil) 
	fmt.Println(info1) // [姓名:张三 年龄:18 成绩:99]

	//4、执行方法传入参数 （注意需要使用《值变量》，并且要注意参数,接收的参数是[]reflect.Value的切片）
	var params []reflect.Value
	params = append(params, reflect.ValueOf("李四"))
	params = append(params, reflect.ValueOf(34))
	params = append(params, reflect.ValueOf(78))
	v.MethodByName("SetInfo").Call(params) // 执行方法传入参数

	info2 := v.MethodByName("GetInfo").Call(nil)
	fmt.Println(info2) // [姓名:李四 年龄:34 成绩:78]

	//  5、获取方法数量
	fmt.Println("方法数量:", t.NumMethod()) // 方法数量: 3
}

func main() {
	stu1 := Student{
		Name: "张三",
		Age: 18,
		Score: 99,
	}

	// printStructField(stu1)

	printStructFn(&stu1)

	fmt.Printf("%#v \n", stu1) // main.Student{Name:"张三", Age:18, Score:99} 
}