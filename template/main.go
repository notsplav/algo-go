package template

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)   // буфер для чтения
	out := bufio.NewWriter(os.Stdout) // буфер для записи
	defer out.Flush()                 // в конце выгрузить буфер на экран

	var x int
	fmt.Fscan(in, &x)    // как Scan, но читает из буфера in
	fmt.Fprintln(out, x) // как Println, но пишет в буфер out
}
