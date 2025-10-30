package main

import (
	"fmt"

	"github.com/Mentor-Paris/CleanMyWorkspace/Clean"
	CleanMyWorkspace "github.com/Mentor-Paris/CleanMyWorkspace/cleanmyworkspace"
)

func main() {
	workspace := CleanMyWorkspace.GenererateWorkSpace()

	fmt.Println("Souk original :")
	for _, row := range *workspace {
		for _, item := range row {
			if item == nil {
				fmt.Print("|nil")
			} else {
				fmt.Print("|" + *item)
			}
		}
		fmt.Println("|")
	}

	cleaned := Clean.CleanWorkSpace(workspace)

	fmt.Println("\nSouk nettoyé :")
	for _, row := range *cleaned {
		for _, item := range row {
			if item == nil {
				fmt.Print("|nil")
			} else {
				fmt.Print("|" + *item)
			}
		}
		fmt.Println("|")
	}
}
