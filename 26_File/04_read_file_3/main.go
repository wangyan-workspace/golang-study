package main

import (
	"fmt"
	"io/ioutil"
)

/*
	三、读取文件（方法3）ioutil 读取文件

		打开关闭文件的方法它都封装好了只需要一句话就可以读取

		ioutil.ReadFile("./main.go")
*/

func main() {
	// ioutil按行读取示例
	byteStr, err := ioutil.ReadFile("./main.go")

	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(byteStr))
}
