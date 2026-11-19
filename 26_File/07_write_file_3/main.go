package main

import (
	"fmt"
	"io/ioutil"
)

/*
	三、写入文件（方法3） ioutil 写入文件

			str := "hello golang"
			err := ioutil.WriteFile("C:/test.txt", []byte(str), 0666)
*/

func main() {
	str := "hello golang"
	err := ioutil.WriteFile("./test.txt", []byte(str), 0666)

	if err != nil {
		fmt.Println("write file failed, err:", err)
		return
	}
}
