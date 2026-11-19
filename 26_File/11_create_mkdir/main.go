package main

import (
	"fmt"
	"os"
)

/*
	创建目录

			err := os.Mkdir("./abc", 0755)
			err := os.MkdirAll("dir1/dir2/dir3", 0755) //创建多级目录

	目录权限要带执行位，常用 0755（rwxr-xr-x）。
	0666 是 rw-rw-rw-，没有 x。umask 为 022 时实际落到磁盘上是 0644（rw-r--r--），仍然进不去。
	对目录来说，x 表示可以进入，并在里面创建下一级内容。
	MkdirAll 会先创建 dir1，再用同样的权限创建 dir1/dir2；dir1 没有 x 时，就会报 mkdir ./dir1/dir2: permission denied。
	普通文件可以用 0666，目录不要用 0666。
*/

func main() {
	err := os.Mkdir("./abc", 0666) // 一次创建一个目录
	if err != nil {
		fmt.Println(err)
	}

	err2 := os.MkdirAll("./dir1/dir2/dir3", 0755) //创建多级目录
	if err2 != nil {
		fmt.Println(err2)
	}
}
