package main

import (
	"fmt"
	"time"
)

var jobVerySlow = 50_000_000

func main() {
	timeStart := time.Now()
	appendSlicesUsingMake()
	fmt.Println("The job finished using append in: ", time.Since(timeStart))
}

func appendSlices() []int {
	var s []int
	for i := 0; i < jobVerySlow; i++ {
		s = append(s, i)
	}

	return s
}

func appendSlicesUsingMake() []int {
	s := make([]int, jobVerySlow) 
	for i := 0; i < jobVerySlow; i++ {
		s[i] = i
	}

	return s
}
