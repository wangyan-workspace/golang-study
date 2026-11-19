package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

/*
	二、读取文件（方法2）bufio 读取文件

			1、只读方式打开文件 file,err := os.Open()

			2、创建reader对象  reader := bufio.NewReader(file)

			3、ReadString读取文件  line, err := reader.ReadString('\n')

			4、关闭文件流 defer file.Close()
*/

func main() {
	file, err := os.Open("./main.go")
	defer file.Close() // 必须得关闭文件流

	if err != nil {
		fmt.Println(err)
		return
	}

	// bufio 读取文件
	var fileStr string
	reader := bufio.NewReader(file)

	for {
		str, err := reader.ReadString('\n') //表示一次读取以行

		if err == io.EOF {
			fileStr += str // 最后一次读取的内容
			break
		}

		if err != nil {
			fmt.Println(err)
			return
		}

		fileStr += str // 累加每次读取的内容
	}
	fmt.Println(fileStr)
}
