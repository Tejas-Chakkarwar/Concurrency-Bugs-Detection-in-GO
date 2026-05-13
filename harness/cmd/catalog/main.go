package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/tejaschakkarwar/concurrency-bug-study/harness/internal"
)

func main() {
	bugsDir := flag.String("bugs", "bugs", "Path to bugs directory")
	outputFile := flag.String("output", "docs/bug_catalog.md", "Output Markdown file")
	flag.Parse()

	manifests, err := internal.LoadCatalog(*bugsDir)
	if err != nil {
		log.Fatalf("loading catalog: %v", err)
	}

	if err := os.MkdirAll("docs", 0755); err != nil {
		log.Fatalf("creating docs dir: %v", err)
	}

	f, err := os.Create(*outputFile)
	if err != nil {
		log.Fatalf("creating output file: %v", err)
	}
	defer f.Close()

	fmt.Fprintln(f, "# Bug Catalog")
	fmt.Fprintln(f, "")
	fmt.Fprintln(f, "> Auto-generated from manifest.yaml files. Run `make catalog` to update.")
	fmt.Fprintln(f, "")
	fmt.Fprintln(f, "| ID | Category | Title | Detection |")
	fmt.Fprintln(f, "|---|---|---|---|")

	for _, m := range manifests {
		tools := []string{}
		if m.Detection.RaceDetector {
			tools = append(tools, "race")
		}
		if m.Detection.GoVet {
			tools = append(tools, "vet")
		}
		if m.Detection.GoDeadlock {
			tools = append(tools, "go-deadlock")
		}
		if m.Detection.Staticcheck {
			tools = append(tools, "staticcheck")
		}
		if m.Detection.Timeout {
			tools = append(tools, "timeout")
		}
		detection := strings.Join(tools, ", ")
		if detection == "" {
			detection = "—"
		}
		fmt.Fprintf(f, "| `%s` | %s | %s | %s |\n", m.ID, m.Category, m.Title, detection)
	}

	fmt.Fprintln(f, "")
	fmt.Fprintln(f, "## Detailed Entries")
	fmt.Fprintln(f, "")

	for _, m := range manifests {
		fmt.Fprintf(f, "### %s\n\n", m.ID)
		fmt.Fprintf(f, "**Category:** %s\n\n", m.Category)
		fmt.Fprintf(f, "**Title:** %s\n\n", m.Title)
		fmt.Fprintf(f, "%s\n\n", strings.TrimSpace(m.Description))
		fmt.Fprintln(f, "**Variants:**")
		fmt.Fprintln(f, "")
		for _, v := range m.Variants {
			fmt.Fprintf(f, "- `%s` (%s) — expected: `%s`\n", v.Name, v.File, v.ExpectedBehavior)
		}
		fmt.Fprintln(f, "")
		if m.PaperNotes != "" {
			fmt.Fprintf(f, "> %s\n\n", strings.TrimSpace(m.PaperNotes))
		}
		fmt.Fprintln(f, "---")
		fmt.Fprintln(f, "")
	}

	fmt.Printf("Wrote %d bugs to %s\n", len(manifests), *outputFile)
}
