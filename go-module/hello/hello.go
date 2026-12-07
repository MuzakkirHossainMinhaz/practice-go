package main

import (
	"fmt"
	"log"

	"practice-go/go-modules/greetings"
)

// getGreetings returns greeting messages for the given names.
// This function is separated from main to make it testable.
func getGreetings(names []string) (map[string]string, error) {
	return greetings.Hellos(names)
}

func main() {
	// Set properties of the predefined Logger,
	// including the log entry prefix and a flag to disable printing
	// the time, source file, and line number.
	log.SetPrefix("greetings: ")
	log.SetFlags(0)

	// Request a greeting message.
	// message, err := greetings.Hello("Minhaz")

	// A slice of names.
	names := []string{"Minhaz", "Suraya", "Ahmad"}

	// Request greeting messages for the names.
	messages, err := getGreetings(names)
	// If an error was returned, print it to the console and exit the program.
	if err != nil {
		log.Fatal(err)
	}

	// If no error was returned, print the returned message to the console.
	fmt.Println(messages)
}
