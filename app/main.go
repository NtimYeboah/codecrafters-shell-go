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

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("$ ")

		builtInCommandfound := false
		
		command, _ := reader.ReadString('\n')

		// exit command
		command = strings.TrimSpace(command)
		if command == "exit" {
			break
		}
		
		// echo command
		if strings.HasPrefix(command, "echo ") {
			fmt.Println(command[5:])

		// type command
		} else if strings.HasPrefix(command, "type ") {
			builtInCommands := []string{"exit", "echo", "type"}
			stringToCompare := command[5:]

			for _, value := range builtInCommands {
				if value == stringToCompare {
					builtInCommandfound = true
				}
			}

			if builtInCommandfound == true {
				fmt.Println(stringToCompare + " is a shell builtin")
			} else {
				fmt.Println(stringToCompare + ": not found")
			}

		} else {
			fmt.Println(command +": command not found")
		}
	}
}
