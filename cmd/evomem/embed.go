package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/forgeprint/evomem/core/embed"
	"github.com/forgeprint/evomem/core/recall"
	"github.com/forgeprint/evomem/shared/database"
)

// embeddingClient is the model search by meaning asks, from the environment
// (ADR-0043). embed.ErrNotConfigured means the feature is off.
//
// The query prefix is looked up rather than read: unset means the default
// model's own, while set-and-empty means none, for a model that wants none.
func embeddingClient() (*embed.Client, error) {
	prefix, ok := os.LookupEnv("EVOMEM_EMBEDDING_QUERY_PREFIX")
	if !ok {
		prefix = embed.DefaultQueryPrefix
	}
	return embed.New(embed.Config{
		BaseURL:     os.Getenv("EVOMEM_EMBEDDING_URL"),
		Token:       os.Getenv("EVOMEM_EMBEDDING_TOKEN"),
		Model:       os.Getenv("EVOMEM_EMBEDDING_MODEL"),
		QueryPrefix: prefix,
	})
}

// searcherFor is what a command searches with: by words and meaning when a
// model is configured, by words alone when it is not. A configuration that
// cannot be read is said on log and searched by words, because a typo in a
// variable should not stop a search.
func searcherFor(db *database.DB, log io.Writer) (*recall.Searcher, *embed.Client) {
	client, err := embeddingClient()
	if err != nil {
		if !errors.Is(err, embed.ErrNotConfigured) {
			fmt.Fprintf(log, "search by meaning is off: %v\n", err)
		}
		return recall.New(db, nil, log), nil
	}
	s := recall.New(db, client, log)
	s.MinSimilarity = minSimilarity(log)
	return s, client
}

// minSimilarity is the floor a note's similarity has to exceed to be found
// by meaning. It belongs to the model, as the prefix does, so a model other
// than the default needs its own: scripts/measure-recall.sh measures one.
// A value that is not a number in [-1, 1) is said on log and the default
// is used.
func minSimilarity(log io.Writer) float64 {
	raw := os.Getenv("EVOMEM_EMBEDDING_MIN_SIMILARITY")
	if raw == "" {
		return recall.DefaultMinSimilarity
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || !(v >= -1 && v < 1) {
		fmt.Fprintf(log, "EVOMEM_EMBEDDING_MIN_SIMILARITY=%q is not a number from -1 up to 1; using %v\n",
			raw, recall.DefaultMinSimilarity)
		return recall.DefaultMinSimilarity
	}
	return v
}

// cmdEmbed brings every note's vector up to date, once, from a terminal.
// `evomem serve` does the same in the background; this is for a store it is
// not running against, and for seeing where things stand.
func cmdEmbed(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("embed", flag.ContinueOnError)
	batch := fs.Int("batch", embed.DefaultBatch, "how many notes go in one request")
	if err := fs.Parse(args); err != nil {
		return err
	}

	client, err := embeddingClient()
	if errors.Is(err, embed.ErrNotConfigured) {
		fmt.Fprintln(out, "search by meaning is off: no model is configured.")
		fmt.Fprintln(out, "Set EVOMEM_EMBEDDING_URL to an OpenAI-compatible server to turn it on.")
		return nil
	}
	if err != nil {
		return err
	}

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	ctx := context.Background()
	r, sweepErr := embed.Sweep(ctx, db, client, *batch)
	fmt.Fprintf(out, "%d embedded", r.Embedded)
	if r.Changed > 0 {
		fmt.Fprintf(out, ", %d changed while they were embedded", r.Changed)
	}
	if r.Failed > 0 {
		fmt.Fprintf(out, ", %d refused by the model", r.Failed)
	}
	fmt.Fprintln(out)

	current, total, err := db.EmbeddingCoverage(ctx, client.Model())
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%d of %d notes searchable by meaning with %s\n", current, total, client.Model())
	return sweepErr
}
