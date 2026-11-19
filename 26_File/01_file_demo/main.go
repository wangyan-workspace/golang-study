package main

import (
	"fmt"
	"os"
)

func main() {
	// 只读方式打开当前目录下的main.go文件 /Users/wangyan/Desktop/golang-study/26_File/01_file_demo/main.go
	// file, err := os.Open("/Users/wangyan/Desktop/golang-study/26_File/01_file_demo/main.go") // 绝对路径
	file, err := os.Open("./main.go") // 相对路径
	defer file.Close()                // 必须得关闭文件流

	if err != nil {
		fmt.Println(err)
		return
	}

	// 操作文件
	fmt.Println(file) // &{0x14000118120}
}
