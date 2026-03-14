package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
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
			command := command[5:]

			for _, value := range builtInCommands {
				if value == command {
					builtInCommandfound = true
				}
			}

			if builtInCommandfound == true {
				fmt.Println(command + " is a shell builtin")
			} else { // Not a built in command
				// your shell must go through every directory in PATH. For each directory
				//1. Check if a file with the command name exists.
				path, err := exec.LookPath(command)

				if err != nil {
					fmt.Println(command + ": not found")
				} else {
					//2. Check if the file has execute permissions.
					info, err := os.Stat(path)

					if err != nil {
						fmt.Println(command + ": not found")
					}

					//3. If the file exists and has execute permissions, print <command> is <full_path> and stop.
					if info.Mode() & 0111 != 0 {
						fmt.Println(command + " is " + path)
					} else {
						fmt.Println(command + ": not found")
					}
				}
				
				//4. If the file exists but lacks execute permissions, skip it and continue to the next directory.
				// If no executable is found in any directory, print <command>: not found.
			}
		} else {
			fmt.Println(command +": command not found4")
		}
	}
}
