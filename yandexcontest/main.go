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
	if troom <= tcond && (rez == "heat" || rez == "auto") {
		fmt.Fprintln(out, tcond)
	} else if troom <= tcond && (rez == "fan" || rez == "freeze") {
		fmt.Fprintln(out, troom)
	} else if troom > tcond && (rez == "auto" || rez == "freeze") {
		fmt.Fprintln(out, tcond)
	} else if troom >= tcond && (rez == "fan" || rez == "heat") {
		fmt.Fprintln(out, troom)
	}
}
