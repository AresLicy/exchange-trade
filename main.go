package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello order service ...")

	server := NewServer()
	server.StartListen()

}
