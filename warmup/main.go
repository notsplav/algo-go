package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)   // буфер для чтения
	out := bufio.NewWriter(os.Stdout) // буфер для записи
	defer out.Flush()                 // в конце выгрузить буфер на экран

	var n, x, max, sum int
	max = math.MinInt
	fmt.Fscan(in, &n) // как Scan, но читает из буфера in
	// как Println, но пишет в буфер out

	for i := 0; i < n; i++ {
		fmt.Fscan(in, &x)
		if max < x {
			max = x
		}
		sum += x

	}
	fmt.Fprintln(out, sum, max)
}
