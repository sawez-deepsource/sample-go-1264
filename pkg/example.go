package pkg

import "fmt"

// HasEmptyCheck has an empty-string length check (DeepSource should flag).
func HasEmptyCheck(s string) {
	if len(s) == 0 {
		return
	}
	fmt.Println(s)
}

// IneffAssign has an ineffective assignment (DeepSource should flag).
func IneffAssign() int {
	x := 1
	x = 2
	return x
}
