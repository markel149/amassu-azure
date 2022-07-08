package main

import (
	"fmt"
	"os"
)

func main() {

	data, err := os.ReadFile("./id")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(data))

}
