package main

import (
	"log"

	"example.com/greetings"
)

func main() {
	log.Default().SetPrefix("greetings: ")
	log.Default().SetFlags(0)

	names := []string{"Gladys", "Samantha", "Darrin"}
	messages, err := greetings.Hellos(names)
	if err != nil {
		log.Fatal(err)
	}

	log.Println(messages)
}
