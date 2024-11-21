package main

import (
	"fmt"
)

func ThirdTimeIsACharm(str string) string {
	if len(str) == 0 {
		return "\n"
	}
	if len(str)<3 {
		return "\n"
	}
	myRes := ""
	for i:=2; i<len(str); i= i+ 3 {
		myRes += string(str[i])

	}
	return myRes + "\n"
}

func main() {
	fmt.Print(ThirdTimeIsACharm("123456789"))
	fmt.Print(ThirdTimeIsACharm(""))
	fmt.Print(ThirdTimeIsACharm("a b c d e f"))
	fmt.Print(ThirdTimeIsACharm("12"))
}