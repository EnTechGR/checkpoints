package main

import (
	"os"
	"fmt"
)



func main(){
	if len(os.Args) !=3 {
		return 
	}

	str1 := os.Args[1]
	str2 := os.Args[2]
	myCount := 0
	var myString string 

	for i:=0; i<len(str1); i++ {
		for j:=myCount; j<len(str2); j++ {
			if str1[i] == str2[j] {
				myString += string(str1[i])
				//fmt.Println(myString)
				myCount = j + 1
				break
			}
		}
	}

	if myString == str1 {
		fmt.Println(myString) 
	} else {
		return
	}


}