package main

import (
	"flag"
	"fmt"
	"strings"

	"rsc.io/quote"
)

// Greet generates the greeting message based on name and uppercase flag
func Greet(name string, upper bool) string {
	message := fmt.Sprintf("Hello, %s!", name)
	if upper {
		message = strings.ToUpper(message)
	}
	return message
}

func main() {
	// 1. Define flags
	namePtr := flag.String("name", "World", "The name to greet")
	countPtr := flag.Int("n", 1, "Number of times to greet")
	upperPtr := flag.Bool("upper", false, "Print in uppercase")

	// 2. Parse the flags
	flag.Parse()

	// 3. Use the values
	message := Greet(*namePtr, *upperPtr)

	// Loop to print the message n times
	for i := 0; i < *countPtr; i++ {
		if *namePtr == "World" && i == 0 {
			// If strictly default, maybe mix in our quote library?
			fmt.Println(quote.Go())
		} else {
			fmt.Println(message)
		}
	}
}
