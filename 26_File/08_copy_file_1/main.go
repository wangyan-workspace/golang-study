package main

import (
	"fmt"
	"io/ioutil"
)

/*
	一、方法1
		input, err := ioutil.ReadFile(srcFileName)

		err = ioutil.WriteFile(dstFileName, input, 0644)
*/

// 自己编写一个函数，接收两个文件路径 srcFileName dstFileName
func copy(srcFileName string, dstFileName string) (err error) {
	byteStr, err1 := ioutil.ReadFile(srcFileName)

	if err1 != nil {
		return err1
	}

	err2 := ioutil.WriteFile(dstFileName, byteStr, 0666)

	if err2 != nil {
		return err2
	}

	return nil
}

func main() {
	src := "./test.txt"
	dst := "./copy-file-test.txt"
	err := copy(src, dst)

	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("复制文件成功")
}
