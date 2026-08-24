package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: test-gen <source-file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	re := regexp.MustCompile("^func\\s+([A-Z][A-Za-z0-9_]*)")
	scanner := bufio.NewScanner(f)
	funcs := []string{}
	for scanner.Scan() {
		if m := re.FindStringSubmatch(scanner.Text()); m != nil {
			funcs = append(funcs, m[1])
		}
	}
	fmt.Println("Test Generator")
	fmt.Println("==============")
	fmt.Printf("Exported functions found: %d\n\n", len(funcs))
	for _, fn := range funcs {
		fmt.Printf("func Test_%s(t *testing.T) {\n", fn)
		fmt.Printf("    // TODO: test %s\n", fn)
		fmt.Println("    t.Run(\"basic\", func(t *testing.T) {")
		fmt.Println("        // arrange")
		fmt.Println("        // act")
		fmt.Println("        // assert")
		fmt.Println("    })")
		fmt.Println("}")
		fmt.Println()
	}
}
