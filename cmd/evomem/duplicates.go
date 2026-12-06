package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/forgeprint/evomem/core/recall"
	"github.com/forgeprint/evomem/shared/models"
)

// cmdDuplicates lists notes that look like the same note, within each
// project, and changes nothing (ADR-0043 §6).
func cmdDuplicates(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("duplicates", flag.ContinueOnError)
	project := fs.String("project", "", "one project; every project, each on its own, when unset")
	threshold := fs.Float64("threshold", recall.DefaultDuplicateThreshold,
		"cosine similarity at or above which two notes are listed")
	if err := fs.Parse(args); err != nil {
		return err
	}

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	ctx := context.Background()

	_, client := searcherFor(db, os.Stderr)
	model := ""
	if client != nil {
		model = client.Model()
	}

	projects := []string{*project}
	if *project == "" {
		summaries, err := db.Projects(ctx)
		if err != nil {
			return err
		}
		projects = projects[:0]
		for _, p := range summaries {
			projects = append(projects, p.ProjectID)
		}
	}

	total := 0
	for _, p := range projects {
		pairs, err := recall.Duplicates(ctx, db, model, p, *threshold)
		if err != nil {
			return err
		}
		if len(pairs) == 0 {
			continue
		}
		noun := "pairs"
		if len(pairs) == 1 {
			noun = "pair"
		}
		fmt.Fprintf(out, "%s: %d %s\n", p, len(pairs), noun)
		for _, pair := range pairs {
			label := fmt.Sprintf("%.2f", pair.Similarity)
			if pair.Identical {
				label = "identical"
			}
			fmt.Fprintf(out, "  %-9s %s  %s\n", label, pair.A.ID, pair.B.ID)
			fmt.Fprintf(out, "            %s\n", gist(pair.A))
			if !pair.Identical {
				fmt.Fprintf(out, "            %s\n", gist(pair.B))
			}
		}
		total += len(pairs)
	}

	if total == 0 {
		fmt.Fprintln(out, "no duplicates found")
	}
	if model == "" {
		fmt.Fprintln(out, "Only identical notes were looked for: similar ones need a model.")
		fmt.Fprintln(out, "Set EVOMEM_EMBEDDING_URL to look for those too.")
	}
	if total > 0 {
		fmt.Fprintln(out, "nothing was deleted; `evomem delete <id>` removes the one you choose.")
	}
	return nil
}

func gist(n *models.Note) string {
	s := strings.Join(strings.Fields(n.Content), " ")
	if r := []rune(s); len(r) > 70 {
		s = string(r[:70]) + "…"
	}
	return fmt.Sprintf("%q", s)
}
