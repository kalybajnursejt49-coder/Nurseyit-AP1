package main

import (
	"fmt"
	"github.com/kalybajnursejt49-coder/Nurseyit-AP1/task1/roman"
)

func main() {
	for _, n := range []int{1994, 2026, 3999, 0, 4000} {
		s, err := roman.ToRoman(n)
		if err != nil {
			fmt.Printf("ToRoman(%d): error: %v\n", n, err)
		} else {
			fmt.Printf("ToRoman(%d) = %s\n", n, s)
		}
	}
	for _, s := range []string{"MMXXVI", "mcmxciv", "IIII", "IC", "ABC"} {
		n, err := roman.FromRoman(s)
		if err != nil {
			fmt.Printf("FromRoman(%q): error: %v\n", s, err)
		} else {
			fmt.Printf("FromRoman(%q) = %d\n", s, n)
		}
	}
	for n := 1; n <= 3999; n++ {
		s, _ := roman.ToRoman(n)
		back, err := roman.FromRoman(s)
		if err != nil || back != n {
			panic("round trip failed")
		}
	}
	fmt.Println("round trip 1..3999: OK")
}

