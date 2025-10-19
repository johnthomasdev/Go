package main

import (
	"fmt"
	"strconv"
	"unicode/utf8" // we have to use this to find length of the string using len() gives the byte size
)

func main(){
	var x int = 5
	// basically keyword variable name followed by the data type
	// you can instetad do but cant use it outside the funciton
	y := 6

	fmt.Println(x)
	fmt.Println(y)

	x = 3
	y = 2
	fmt.Println(x/y) // this basically returns the int value as both are ints

	var s string = "hello world"
	fmt.Println(s)

	// rune count gives the integer but we convert it to string using strconv Itoa (integer to ASCII)
	fmt.Println("Length of the string is: " + strconv.Itoa(utf8.RuneCountInString(s)))

	// rune is basically int32	

	var z bool = true
	fmt.Println(z)

	var g = false // you dont have to mention the data type as it will be inferred
	fmt.Println(g)

	a,b := 1,2
	fmt.Println(a,b)

}