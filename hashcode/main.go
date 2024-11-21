package main

import (
	"fmt"
)

// func HashCode(dec string) string {
// 	myRes := ""
// 	for _, c := range dec {
// 		// Calculate the hashed value
// 		myVar := (int(c) + len(dec)) % 127
		
// 		// Check if the character is unprintable (ASCII range 0-31, excluding space)
// 		if myVar <= 31 { 
// 			myVar += 33
// 		}

// 		myRes += string(myVar)
// 	}
// 	return myRes
// }

func HashCode(dec string) string {
	myRes := ""
	for _,c := range dec {
		myVar := (int(c) + len(dec))%127
		if myVar>=0 && myVar<=127 {
			myRes += string(myVar)
		} else {
			myRes += string(myVar+33)

		}
	}
	return myRes
}

func main() {
	fmt.Println(HashCode("A"))
	fmt.Println(HashCode("AB"))
	fmt.Println(HashCode("BAC"))
	fmt.Println(HashCode("Hello World"))
}