
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	args := []string{}
	for _, a := range os.Args[1:] {
		if !strings.HasPrefix(a, "--lang") {
			args = append(args, a)
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	var err error
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1304 1.0.0")
	case "demo":
		var plan ProjectPlan
		plan, err = designProject(demoProject)
		if err == nil {
			printJSON(plan)
		}
	case "design":
		if len(args) < 2 {
			err = fmt.Errorf("usage: ara1304 design <file.json>")
			break
		}
		var data []byte
		data, err = os.ReadFile(args[1])
		if err != nil {
			break
		}
		var in ProjectInput
		if err = json.Unmarshal(data, &in); err != nil {
			break
		}
		var plan ProjectPlan
		plan, err = designProject(in)
		if err == nil {
			printJSON(plan)
		}
	case "grafico":
		if len(args) > 1 {
			err = os.WriteFile(args[1], []byte(graficoSVG()), 0o644)
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		err = serve()
	default:
		err = fmt.Errorf("usage: ara1304 [demo|design <file.json>|grafico [path]|serve|--version] [--lang en|pt|es]")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
