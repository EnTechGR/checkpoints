package main

func AlphaCount(s string) int {
	myCount := 0
	for _,c := range(s) {
		if c>='A' && c<='Z' || c>='a' && c<='z' {
			myCount += 1
		}
	}
	return myCount

}