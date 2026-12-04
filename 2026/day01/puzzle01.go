//go:build ignore

package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	m := make(map[int]int)
	var id int
	for _, line := range lines {
		id, _ = strconv.Atoi(line)
		m[id] += 1
	}

	c1, c2, c3 := id, id, id
	for k, v := range m {
		if v >= m[c1] {
			c3 = c2
			c2 = c1
			c1 = k
		} else if v >= m[c2] {
			c3 = c2
			c2 = k
		} else if v >= m[c3] {
			c3 = k
		}
	}

	fmt.Println(c1 * c2 * c3)
}
