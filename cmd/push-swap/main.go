package main

import (
	"os"
	"fmt"
	"strconv"
)

func main() {
	list, err := intSlice(os.Args[1:])
	if err != nil {
		fmt.Println("Error")
	} else {
		fmt.Println(listu)
	}
}

func intSlice(strs []string) ([]int, error) {
	ints := []int{}
	for _, str := range strs {
		i, err := strconv.Atoi(str)
		if err != nil {
			return nil, err
		}
		ints = append(ints, i)
	}
	return ints, nil
}
