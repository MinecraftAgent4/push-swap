package main

import (
	"fmt"
)

func main() {
	fmt.Println(operation("rra", []int{1,2,3}, []int{}))
}

func isSorted(list []int) bool {
	for i := 0; i <= len(list); i++ {
		if list[i] > list[i+1] {return false}
	}
	return true
}

func operation(oper string, a []int, b []int) ([]int,[]int) {
	switch oper {
	case "pa":
		a = append([]int{b[0]}, a...)
		b = b[1:]
	case "pb":
		b = append([]int{a[0]}, b...)
		a = a[1:]
	case "sa":
		a[0],a[1] = a[1],a[0]
	case "sb":
		b[0],b[1] = b[1],b[0]
	case "ss":
		a[0],a[1] = a[1],a[0]
		b[0],b[1] = b[1],b[0]
	case "ra":
		a = append(a, a[0])
		a = a[1:]
	case "rb":
		b = append(b, b[0])
		b = b[1:]
	case "rr":
		a = append(a, a[0])
		a = a[1:]
		b = append(b, b[0])
		b = b[1:]
	case "rra":
		a = append([]int{a[len(a)-1]}, a...)
		a = a[:len(a)-1]
	case "rrb":
		b = append([]int{b[len(b)-1]}, b...)
		b = b[:len(b)-1]
	case "rrr":
		a = append([]int{a[len(a)-1]}, a...)
		a = a[:len(a)-1]
		b = append([]int{b[len(b)-1]}, b...)
		b = b[:len(b)-1]	
	}
	return a, b
}