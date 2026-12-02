package main

import "fmt"

// 定义手机结构体, 表示手机设备
type Phone struct {
	Name string // 手机名称
}

// Start 实现Usber接口的Start方法
func (p Phone) Start() {
	fmt.Println(p.Name, "开始工作")
}

// Stop 实现Usber接口的Stop方法
func (p Phone) Stop() {
	fmt.Println(p.Name, "停止工作")
}

// GetDevice 实现Usber接口的GetDevice方法
func (p Phone) GetDevice() Phone {
	return p
}

// ---------------------------------------

// 定义相机结构体, 表示相机设备
type Camera struct {
	Name string // 相机品牌
}

// Start 实现Usber接口的Start方法
func (c Camera) Start() {
	fmt.Println(c.Name, "开始工作")
}

// Stop 实现Usber接口的Stop方法
func (c Camera) Stop() {
	fmt.Println(c.Name, "停止工作")
}

// GetDevice 实现Usber接口的GetDevice方法
func (c Camera) GetDevice() Camera {
	return c
}

// ---------------------------------------

// 定义一个Usber接口 泛型接口定义了USB设备的基本操作
// T 代表设备的具体类型
type Usber[T any] interface {
	Start()       // 启动设备
	Stop()        // 停止设备
	GetDevice() T // 获取具体的设备实例
}

// ---------------------------------------

// 定义电脑结构体 - 使用泛型 ， T 代表连接到电脑的设备类型
type Computer[T any] struct {
	Name string // 电脑名称
}

func (c Computer[T]) Work(usb Usber[T]) {
	// 启动设备
	usb.Start()
	// 停止设备
	usb.Stop()

	// 通过GetDevice方法获取具体的设备信息并打印
	device := usb.GetDevice()
	fmt.Printf("设备信息: %+v\n", device)
}

func main() {
	// 创建手机设备实例
	phone := Phone{
		Name: "iphone",
	}

	// 创建相机设备实例
	camera := Camera{
		Name: "nikon",
	}

	// 创建适用于手机的电脑实例并执行工作流程
	computer := Computer[Phone]{
		Name: "itying的电脑",
	}
	computer.Work(phone) // iphone 开始工作 iphone 停止工作 设备信息: {Name:iphone}

	// 创建适用于相机的电脑实例并执行工作流程
	// 注意：对于不同类型的设备，需要创建对应类型的电脑实例
	computer2 := Computer[Camera]{
		Name: "itying的电脑",
	}
	computer2.Work(camera) // nikon 开始工作 nikon 停止工作 设备信息: {Name:nikon}
}
