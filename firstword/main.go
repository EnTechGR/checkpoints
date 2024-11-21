package main


import (
    "fmt"

    //"piscine"
)

func FirstWord(s string) string {
	myStr := ""
	started := false

	for i := 0; i < len(s); i++ {
		// Check if the character is part of a word
		if s[i] != ' ' {
			myStr += string(s[i])
			started = true
		} else if started {
			// Stop when we encounter a space after starting a word
			break
		}
	}

	return myStr + "\n"
}


func main() {
    fmt.Print(FirstWord("hello there"))
    fmt.Print(FirstWord(""))
    fmt.Print(FirstWord("hello   .........  bye"))
	fmt.Print(FirstWord("             a as"))
	fmt.Print(FirstWord("   f     d"))
	fmt.Print(FirstWord("   asd    ad"))
	fmt.Print(FirstWord("   salut !!! "))
	fmt.Print(FirstWord(" salut ! ! !"))
	fmt.Print(FirstWord("salut ! !"))
}