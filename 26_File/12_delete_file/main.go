package main

import (
	"fmt"
	"os"
)

/*
	删除文件或目录删除目录和文件

			err := os.Remove("t.txt")

			err := os.RemoveAll("aaa")
*/

func main() {
	// 1、删除一个文件
	err := os.Remove("./aaa.txt")
	if err != nil {
		fmt.Println(err)
	}

	// 2、删除一个目录
	err2 := os.Remove("./aaa")
	if err2 != nil {
		fmt.Println(err2)
	}

	// 3、删除多个文件
	err3 := os.RemoveAll("dir1")
	if err3 != nil {
		fmt.Println(err3)
	}
}
