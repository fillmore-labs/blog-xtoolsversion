package main

import "regexp"

func main() {
	_, _ = regexp.Compile("(") // trigger SA1000
}
