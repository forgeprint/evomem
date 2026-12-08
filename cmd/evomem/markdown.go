package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/forgeprint/evomem/core/markdown"
)

// cmdImport reads a folder of Markdown files into the store (ADR-0044).
func cmdImport(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	project := fs.String("project", os.Getenv("EVOMEM_PROJECT"),
		"project for files evomem did not write (default $EVOMEM_PROJECT)")
	tainted := fs.Bool("tainted", false, "mark every note as somebody else's words")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir, err := oneFolder(fs.Args())
	if err != nil {
		return err
	}

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	r, err := markdown.Import(context.Background(), db, dir, markdown.Options{ProjectID: *project, Tainted: *tainted})
	fmt.Fprintf(out, "%d added, %d updated, %d unchanged, %d already here\n",
		r.Added, r.Updated, r.Unchanged, r.Duplicates)
	for _, s := range r.Skipped {
		fmt.Fprintf(out, "skipped %s: %s\n", s.Path, s.Reason)
	}
	return err
}

// cmdExport writes every note, or one project's, as Markdown files. It
// deletes nothing (ADR-0044).
func cmdExport(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	project := fs.String("project", "", "one project; every project when unset")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir, err := oneFolder(fs.Args())
	if err != nil {
		return err
	}

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	n, err := markdown.Export(context.Background(), db, dir, *project)
	noun := "notes"
	if n == 1 {
		noun = "note"
	}
	fmt.Fprintf(out, "%d %s written to %s\n", n, noun, dir)
	return err
}

func oneFolder(args []string) (string, error) {
	if len(args) != 1 {
		return "", errors.New("name one folder")
	}
	return args[0], nil
}
