package main

import (
	"log"
)

const (
	USER = "admin"
	PASS = "root"
)

func main() {
	go func() {
		log.Println("ssh:", sshpanel(":22"))
	}()

	select {}

}
