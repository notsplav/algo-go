package main

import "fmt"

func main() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)

	if c+b > a && a+c > b && b+a > c {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
	}
}
