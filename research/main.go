// Standalone policy illustrations. No dependency on the vault, files or keys.
package main

import "fmt"

func permitted(offline, a, b, c bool) bool {
	return offline && ((a && b) || (a && c) || (b && c))
}

// Fictional local records. There is no issuer or cryptographic verifier.
type credential struct {
	alias            string
	completedLessons int
}

func eligible(c credential) bool { return c.completedLessons >= 5 }

func main() {
	fmt.Println("Simulation only. O A B C | recovery policy")
	for m := 0; m < 16; m++ {
		fmt.Printf("%04b | %t\n", m, permitted(m&8 != 0, m&4 != 0, m&2 != 0, m&1 != 0))
	}
	fmt.Println("Local policy only. Five completed lessons qualify.")
	for _, c := range []credential{{"Comet", 4}, {"Orchid", 5}, {"Pine", 9}} {
		fmt.Printf("%s | %t\n", c.alias, eligible(c))
	}
}
