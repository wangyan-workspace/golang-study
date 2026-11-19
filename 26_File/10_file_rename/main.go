package main

import (
	"fmt"
	"os"
)

/*
	文件重命名：

		err := os.Rename("C:/test1.txt", "D:/test1.txt") //只能同盘操作
*/

func main() {
	err := os.Rename("./test-file.txt", "./test-file-rename.txt")

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("重命名成功")
}
