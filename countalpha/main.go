package main

import (
	"fmt"
	//"github.com/01-edu/z01"
)

func CountAlpha(s string) int {
	myCounter := 0
	for _,c := range s {
		if (c >= 'A' && c <='Z') || (c>='a' && c<='z') {
			myCounter++
		}
	}
	return myCounter

}

func main() {
	fmt.Println(CountAlpha("Hello world"))
	fmt.Println(CountAlpha("H e l l o"))
	fmt.Println(CountAlpha("H1e2l3l4o"))
}