package main

import (
	"fmt"
	greetings "golang/learn-golang/greetings"
	"log"
)

func main() {
	log.SetPrefix("greetings: ")
	log.SetFlags(0)

	message, err := greetings.Hello("Rodrigo")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(message)
}
