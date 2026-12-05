package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	var troom, tcond int
	var rez string
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	fmt.Fscan(in, &troom, &tcond, &rez)
	switch rez {
	case "heat":
		if troom <= tcond {
			troom = tcond
		}
	case "freeze":
		if troom > tcond {
			troom = tcond
		}
	case "auto":
		troom = tcond
	}

	fmt.Fprintln(out, troom)
}
