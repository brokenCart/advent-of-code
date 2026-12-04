//go:build ignore

package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

const waypointSequence = "roygbv"

func main() {
	program := strings.TrimSpace(input)
	currentWaypointIndex := 0

	distance := 0
	for _, code := range program {
		toTravel := strings.IndexByte(waypointSequence, byte(code)) - currentWaypointIndex
		if toTravel <= 0 {
			toTravel += len(waypointSequence)
		}
		distance += toTravel
		currentWaypointIndex = (currentWaypointIndex + toTravel) % len(waypointSequence)
	}
	fmt.Println(distance)
}
