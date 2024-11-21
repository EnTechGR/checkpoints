package main

import (
	"fmt"
	//"piscine"
)

// func Gcd(a, b uint) uint {
// 	for b != 0 {
// 		a, b = b, a%b
// 	}
// 	return a
// }

func Gcd(a, b uint) uint {
	myMin := a
	if b<a {
		myMin=b
	}
	myDiv := []int{}
	for i:=1; i<=int(myMin); i++ {
		if int(myMin)%i == 0 {
			myDiv = append(myDiv, i)
		}
	}
	myRes := 0
	for _,n := range myDiv {
		if int(a)%n==0 && int(b)%n==0 {
			myRes = n
		}
	}
	return uint(myRes)

}

func main() {
	fmt.Println(Gcd(42, 10))
	fmt.Println(Gcd(42, 12))
	fmt.Println(Gcd(14, 77))
	fmt.Println(Gcd(17, 3))
}