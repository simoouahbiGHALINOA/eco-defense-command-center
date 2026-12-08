package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-defense-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "mission-event", Priority: 5},
		{ID: "secondary", Action: "mission-event", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Defense operations: %v\n", result.Accepted)
}
