package main

import (
	"fmt"
	"os"
)

func main() {
	// make方法可以创建一个map
	counts := make(map[string]int)
	for _, arg := range os.Args[1:] {
		counts[arg]++
	}
	for line, n := range counts {
		if n > 1 {
			// Printf方法是格式化输出，%d表示整数，%s表示字符串
			fmt.Printf("%d\t%s\n", n, line)
		}
	}
}
