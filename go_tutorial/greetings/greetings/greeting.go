package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

// Hello returns a greeting for the named person.
func Hello(name string) (string, error) {
	// If no name was given, return an error with a message.
	if name == "" {
		return "", errors.New("empty name")
	}

	// Create a message using a random format.
	messsage := fmt.Sprintf(randomFormat(), name)
	return messsage, nil
}

func randomFormat() string {
	formats := []string{"Hi, %v. Welcome!", "Great to see you, %v!", "Hail, %v! Well met!"}
	return formats[rand.Intn(len(formats))]
}

// Hellos returns a map that associates each of the named people with a greeting message.
func Hellos(names []string) (map[string]string, error) {
	messages := make(map[string]string)
	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}
