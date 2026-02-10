package main

import (
	"fmt"
	"learnstructs/users"
)

func main() {
	user1 := users.Profile{
		Name: "darcKai",
		Uid:  "cs117",
		Age:  20,
	}
	fmt.Println("before change")
	fmt.Println(user1.Name)
	fmt.Println(user1.Age)
	fmt.Println(user1.Uid)
	fmt.Println("afer change")
	(&user1).ModfifyAge(44)
	(&user1).ModfifyName("luka modric")
	fmt.Println(user1.Name)
	fmt.Println(user1.Age)
	fmt.Println(user1.Uid)
}
