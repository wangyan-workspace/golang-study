package main

import "fmt"

// 定义手机结构体
type Phone struct {
	Name string
}

func (p Phone) Start() {
	fmt.Println(p.Name, "开始工作")
}

func (p Phone) Stop() {
	fmt.Println(p.Name, "停止工作")
}

// 定义相机结构体
type Camera struct {
	Name string
}

func (c Camera) Start() {
	fmt.Println(c.Name, "开始工作")
}

func (c Camera) Stop() {
	fmt.Println(c.Name, "停止工作")
}

// 定义一个Usber接口
type Usber interface {
	Start()
	Stop()
}

// 定义电脑结构体
type Computer struct {
	Name string
}

func (c Computer) Work(usb Usber) {
	usb.Start()
	usb.Stop()
}

func main() {
	phone := Phone{
		Name: "iphone",
	}
	computer := Computer{}
	computer.Work(phone) // iphone 开始工作 iphone 停止工作

	camera := Camera{
		Name: "nikon",
	}
	computer.Work(camera) // nikon 开始工作 nikon 停止工作
}
