package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	// TODO: Uncomment the code below to pass the first stage
	//fmt.Print("$ ")

	// Captures the user's command in the "command" variable
	//command, _ := bufio.NewReader(os.Stdin).ReadString('\n')

	// Prints the "<command>: command not found" message
	//commandStr := command[:len(command) - 1]
	//fmt.Println(commandStr + ": command not found")


	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("$ ")

		command, _ := reader.ReadString('\n')

		command = strings.TrimSpace(command)
		if command == "exit" {
			break
		}

		if strings.HasPrefix(command, "echo ") {
			fmt.Println(command[5:])
		} else {
			fmt.Println(command[:len(command)-1] +": command not found")
		}
	}
}
