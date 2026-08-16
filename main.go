package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// 从标准输入一行行读，数数总共多少行、多少个词、多少个字符。
// 也可以直接传文件当参数，会去读那个文件。
// 做这个就是图个随手统计，比如 `cat a.txt | go run .`。
func main() {
	var (
		r   io.Reader
		err error
	)
	if len(os.Args) > 1 {
		r, err = os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "打不开文件：%v\n", err)
			os.Exit(1)
		}
		defer r.(*os.File).Close()
	} else {
		r = os.Stdin
	}

	lines, words, chars, err := countText(r)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读的时候出错了：%v\n", err)
		os.Exit(1)
	}

	fmt.Printf("行数：%d\n", lines)
	fmt.Printf("词数：%d\n", words)
	fmt.Printf("字符数：%d\n", chars)
}

// countText 统计 reader 里的行数、词数、字符数（按 rune 算，中文也算一个）。
// 把这段逻辑抽出来是为了能单独测，不用每次都起一个进程喂 stdin。
func countText(r io.Reader) (lines, words, chars int, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines++
		line := sc.Text()
		chars += len([]rune(line))
		// 用空格把一行劈开数词，空行不算词
		for _, w := range strings.Fields(line) {
			if w != "" {
				words++
			}
		}
	}
	return lines, words, chars, sc.Err()
}
