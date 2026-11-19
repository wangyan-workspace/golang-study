package main

import (
	"fmt"
	"io"
	"os"
)

/*
	二、方法2

				source, _ := os.Open(srcFileName)

				destination, _ := os.OpenFile(dstFileName, os.O_CREATE|os.O_WRONLY, 0666)

				n, err := source.Read(buf)

				destination.Write(buf[:n]);
*/

// 自己编写一个函数，接收两个文件路径 srcFileName dstFileName
func copyFile(srcFileName string, dstFileName string) (err error) {
	sFile, err1 := os.Open(srcFileName)
	defer sFile.Close() //必须关闭

	dFile, err2 := os.OpenFile(dstFileName, os.O_CREATE|os.O_WRONLY, 0666)
	defer dFile.Close() //必须关闭

	if err1 != nil {
		return err1
	}

	if err2 != nil {
		return err2
	}

	var tempSlice = make([]byte, 1280)
	for {
		// 读取文件
		n, err := sFile.Read(tempSlice)

		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		// 写入数据
		if _, err := dFile.Write(tempSlice[:n]); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	srcFile := "./test.txt"
	dstFile := "./copy-file-test.txt"

	// 调用CopyFile 完成文件拷贝
	err := copyFile(srcFile, dstFile)

	if err == nil {
		fmt.Printf("拷贝完成\n")
	} else {
		fmt.Printf("拷贝错误 err=%v\n", err)
	}
}
