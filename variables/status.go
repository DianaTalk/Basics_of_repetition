package main

import "fmt"

const (
	ok = iota
	cancelled
	fail
)

func CodeToMessage(code int) string {
	if code == ok {
		return "status ok"
	} else if code == cancelled {
		return "status cancelled"
	} else if code == fail {
		return "status fail"
	} else {
		return "unknown status"
	}

}

func main() {
	fmt.Println(CodeToMessage(0))
	fmt.Println(CodeToMessage(1))
	fmt.Println(CodeToMessage(2))
	fmt.Println(CodeToMessage(45))

}
