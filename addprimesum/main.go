package main

import(
	"os"
	"fmt"
	"strconv"
)

func isPrime(n int) bool {
	if n<2 {
		return false
	}
	for i:=2; i*i<=n; i++ {
		if n%i ==0 {
			return false
		}
	}
	return true
}

func main() {
	if len(os.Args) !=2 {
		fmt.Println("0"+"\n")
		return
	}

	myVar,_ := strconv.Atoi(os.Args[1])
	if myVar <= 0 {
		fmt.Println("0"+"\n")
		return
	}
	mySum := 0
	for i:=2; i<=myVar; i++ {
		if isPrime(i) {
			mySum +=i
		}
	}
	fmt.Println(mySum)
}