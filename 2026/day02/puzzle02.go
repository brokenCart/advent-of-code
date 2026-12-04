//go:build ignore

package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

// did this to prevent writing weird
// wrapping logic
const waypointSequence = "roygbvroygbv"

func main() {
	program := strings.TrimSpace(input)
	currentWaypointIndex := 0
	codeMap := make(map[byte]int)
	for _, code := range program {
		codeMap[byte(code)] += 1
	}

	fmt.Println(codeMap)

	for i := 0; i < len(program); {
		if count := codeMap[waypointSequence[currentWaypointIndex]]; count > 0 {
			for range count {
				fmt.Printf("%c", waypointSequence[currentWaypointIndex])
			}
			codeMap[waypointSequence[currentWaypointIndex]] = 0
			i += count
		} else {
			for j := len(waypointSequence) - 1; j > strings.IndexByte(waypointSequence, waypointSequence[currentWaypointIndex]); j -= 1 {
				if count := codeMap[waypointSequence[j]]; count > 0 {
					for range count {
						fmt.Printf("%c", waypointSequence[j])
					}
					codeMap[waypointSequence[j]] = 0
					i += count
					currentWaypointIndex = j
					break
				}
			}
		}
	}

	fmt.Println()
}
