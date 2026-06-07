package chpy2

import (
	"fmt"
	"flag"
	"strings"

)


var n = flag.Bool("n", false, "omit trailing newline")
var sep = flag.String("s", ",", "seprator")

func Echo() {

	// arr := [...]string{"sd","sd", "sdsa"}
	// fmt.Print(strings.Join(arr[:], ","))
	flag.Parse()
	fmt.Print(strings.Join(flag.Args(), *sep))
	if !*n {
		fmt.Println("here i am ",*n)
	}
}

type users struct {
	name string
	age int
}

func GetUser(name string, age int) users {
	var u users
	u.name = name
	u.age = age
	return u
}

func PrintUser(u users) {
	fmt.Printf("User name:%s and age:%d",u.name,u.age)
}



