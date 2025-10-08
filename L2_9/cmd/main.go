package main

import (
	"fmt"

	"wb-tech-l2/L2_9/pkg/unpacker"
)

func main() {
	str := "a4bc2d5e"

	res, err := unpacker.UnpackString(str)
	if err != nil {
		panic(err)
	}

	fmt.Println(res)
}
