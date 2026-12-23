package roman

import (
	"fmt"
	"strings"
)

var values = []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
var symbols = []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}

func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("%d is out of range 1-3999", n)
	}
	s := ""
	for i, v := range values {
		for n >= v {
			s += symbols[i]
			n -= v
		}
	}
	return s, nil
}

func value(c byte) int {
	switch c {
	case 'I':
		return 1
	case 'V':
		return 5
	case 'X':
		return 10
	case 'L':
		return 50
	case 'C':
		return 100
	case 'D':
		return 500
	case 'M':
		return 1000
	}
	return 0
}

func FromRoman(s string) (int, error) {
	upper := strings.ToUpper(s)
	n := 0
	for i := 0; i < len(upper); i++ {
		v := value(upper[i])
		if v == 0 {
			return 0, fmt.Errorf("invalid symbol '%c' in %q", upper[i], s)
		}
		if i+1 < len(upper) && v < value(upper[i+1]) {
			n -= v
		} else {
			n += v
		}
	}
	canonical, err := ToRoman(n)
	if err != nil || canonical != upper {
		return 0, fmt.Errorf("%q is not a valid Roman numeral", s)
	}
	return n, nil
}
