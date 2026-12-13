// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/alecthomas/kong"

	"github.com/svarin92/evoGo/evaluator"
	"github.com/svarin92/evoGo/ge"
	"github.com/svarin92/evoGo/grammar"
	"github.com/svarin92/evoGo/operators"
	"github.com/svarin92/evoGo/webui"

	"github.com/svarin92/evoCell/config"
	"github.com/svarin92/evoCell/evogo"
	"github.com/svarin92/evoCell/renderer"
)

// examples/hybridation/main.go - Hybridization of evoGo with evoCell on 
// letter.bnf and the "golden" target. "golden" is a mechanical example 
// that does not, on its own, truly showcase the value of evoCell, since 
// evoGo is capable of rapidly reaching the target without the contribution 
// of the tissue. In contrast, a simple target scenario more effectively 
// illustrates the cellular system's mechanics: seeding, ticks, excretions, 
// signals, porosity, harvesting, and rendering. To fully demonstrate the 
// value of evoCell, the "recovery-after-stagnation" regime described below 
// should be used: evoGo runs in isolation until a fitness plateau is reached, 
// at which point the graft (hook) causes the progression curve to rise again.

// Two selectable modes:
// - tissue at-start: the tissue is active from generation 1 (mechanics demo)
// - tissue rescue-at=20: evoGo runs independently until generation 20, then
//   the hook is grafted: the tissue "rescues" a stagnant population (value
//   demo).
var CLI struct {
	File string `arg:"" type:"existingfile" help:"Grammar file (e.g. letter.bnf)."`
	Target string `short:"t" default:"golden" help:"Target phenotype."`
	Tissue string `short:"c" enum:"off,at-start,rescue" default:"at-start" help:"Tissue regime."`
	RescueAt int `default:"20" help:"Generation at which the rescue hook is grafted."`
	World string `short:"w" default:"world.txt" help:"World corpus file: one 'word [weight]' per line (streamed to the plastic nuclei)."`
	Out string `short:"o" default:"." help:"Output directory for tissue.dot and pool.csv."`
	MaxSpan int `short:"n" default:"3" help:"Motif span ceiling (max n of the observed n-grams): 1..3 for variable-granularity validation."`
	Web string `short:"p" default:"" help:"Web UI listen address (e.g. ':8080'). Empty: console only. Serves evoGo's webui (SSE + archived replay)."`
	Export string `short:"e" default:"" help:"Export the run's complete event history to this JSON file (e.g. runs/webt/run.json). Requires -p: the hub lives in the web renderer."`
}

// readWorld loads the world corpus file: one "word [weight]" per line.
// '#' lines and empty lines are ignored. A missing or unreadable file is not
// fatal: a warning is printed and the tissue simply runs without a world
// (visible in the render — no plastic profiles will emerge).
func readWorld(path string) ([]string, map[string]float64) {
	data, err := os.ReadFile(path)

	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: world corpus %q unavailable: %v\n", path, err)
		return nil, nil
	}

	corpus := make([]string, 0)
	freq := make(map[string]float64)

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		word := fields[0]
		corpus = append(corpus, word)

		if len(fields) > 1 {

			if w, err := strconv.ParseFloat(fields[1], 64); err == nil {
				freq[word] = w
			}

		}

	}

	return corpus, freq
}

func main() {
	ctx := kong.Parse(&CLI)

	// Open the grammar file provided as an argument.
	r, err := os.Open(CLI.File)
	ctx.FatalIfErrorf(err, "failed to open grammar")
	defer r.Close()
	
	// Create a new grammar based on the file.
	grammar, err := grammar.NewSpeciesGrammar(ctx, r)
	ctx.FatalIfErrorf(err, "failed to create species grammar")

	// Create an evaluation function that measures the proximity of 
	// individuals to the target.
	fitnessFunc := evaluator.NewFitness(CLI.Target)

	// replacementFunc defines the generational replacement strategy.
	replacementFunc := func(newIndividuals, oldIndividuals []IIndividual, eliteSize int) []IIndividual { 
		return operators.GenerationalReplacement(newIndividuals, oldIndividuals, eliteSize) 
	}
	
	// selectionFunc defines the strategy for selecting parents for 
	// reproduction.
	selectionFunc := func(individuals []IIndividual, tournamentSize int) []IIndividual { 
		return operators.TournamentSelection(individuals, tournamentSize) 
	}

	// Tissue configuration.
	cfg := config.Config{
		Cells: 50,  // Cells: free cardinality (cf. flow, not identity)
		MaxGenerations: 100,
		MutationBoost: 2.5,  // Response to stress signal
		DivisionThreshold: 0.8,
		DeathThreshold: 0.2,
		Porosity: config.PorosityProfile{
			StartPermeability: 0.9,  // porous: exploration (extensive exchange)
			EndPermeability: 0.05,   // sealed: exploitation
			Annealing: config.LinearAnnealing(0.9, 0.05),
		},

		// The codon alphabet: mirrors evoGo's CODONS_SIZE (the host owns
		// the correspondence — evocell stays agnostic). Point mutations
		// draw in [0, 127); zero or negative would disable them.
		CodonCeiling: 127,

		// Observation ceiling of dynamic granularity: -n 1..3 for
		// variable-granularity validation (emergence must follow
		// the world, never the compiled constant).
		MaxMotifSpan: CLI.MaxSpan,
	}

	// The Tissue and Pool Observer.
	obs := renderer.NewObserver(cfg)
	obs.Start()
	defer obs.Stop()

	// The hook: the ONLY hybridization line. It attaches to the Genomizer
	// OF the population (nil-safe pass-through on the evoGo side).
	hook := evogo.NewHook(cfg, obs)

	// The world's corpus: the environment of the cells — a declension of
	// words around "golden" (-en adjectives and their kin). Streamed BEFORE
	// the search: the hook buffers the samples until the tissue is seeded
	// (nil-safe), then diffuses them like a morphogen gradient, so the
	// plastic nuclei can extract regularities (the -en endings) from the
	// very first generation. ⚠ This is the WORLD, never the TARGET: the
	// evaluator's goal never transits through this channel.
	if CLI.Tissue != "off" {
		corpus, freq := readWorld(CLI.World)

		if len(corpus) > 0 {
			hook.StreamWorld(corpus, freq)
		}

	}

	var opts []ge.SearchOption

	switch CLI.Tissue {
	case "at-start":
		opts = append(opts, ge.WithHybridizationHook(hook))  // Hooked since Gen 1	
	case "rescue":
	
		// The tissue only comes into play from RescueAt onwards.
		opts = append(opts, ge.WithHybridizationHook(evogo.NewLazyHook(hook, CLI.RescueAt)))

	case "off":

		// No hook: evoGo without membrane, baseline behavior.
	}

	// Optional web UI (evoGo's webui): -p ':8080' serves the SSE stream
	// and the archived replay. The renderer carries the cellular
	// fragments too (ICellularFragmentRenderer, asserted by the GE).
	if CLI.Web != "" {
		opts = append(opts, ge.WithRendererFor(webui.ServerRendererFor(CLI.Web)))
	}

	bestEver, err := ge.SearchLoop(
		Generations,      // Total number of generations
		PopulationSize,   // Population size
		grammar,          // Grammar used to generate individuals
		CLI.Target,       // Target to be reached: "golden"
		replacementFunc,  // Generational replacement function (here, elitist replacement)
		selectionFunc,    // Parent selection function (here, tournament selection)
		fitnessFunc,      // Evaluation function
		opts...,          // options: WithHybridizationHook (or nothing)
	)
	ctx.FatalIfErrorf(err, "evolution failed: %v\n")

	// Cellular renderer. The output directory is created first:
	// os.Create does not build parent directories, and a -o runs/nX
	// without it fails SILENTLY (the export errors are deliberately
	// non-fatal below — but not at the price of losing the pool).
	if err := os.MkdirAll(CLI.Out, 0o755); err != nil {
		ctx.Fatalf("output directory %q: %v\n", CLI.Out, err)
	}
	
	_ = obs.ExportTissue(CLI.Out + "/tissue.dot")     // zones, cells, HGT
	_ = obs.ExportPoolMetrics(CLI.Out + "/pool.csv")  // pool enrichment + emerging forms
	fmt.Printf("Best individual: %s\n", bestEver)

	// PRE-WIRING AUDIT: the emerging forms of the run — the acquired-
	// immunity candidates (the future "repair enzymes" of evoGo),
	// read with their evidence BEFORE any correction circuit consumes
	// them. Empty list = honest silence: no form reached the support
	// threshold, nothing must be wired.
	if forms := obs.EmergingForms(); len(forms) > 0 {
		fmt.Println("Emerging forms (zone, form, support, last seen at gen):")
	
		for _, f := range forms {
			fmt.Printf("  %-10s %-14s support=%.4f  (gen %d)\n",
				f.Zone, f.Profile, f.Support, f.Gen)
		}
	
	} else {
		fmt.Println("Emerging forms: none (honest silence — no profile consolidated this run)")
	}

	// Optional export of the run's complete history (the hub's replay
	// buffer): ONE self-typed event stream — stats, immune (acquired
	// included), cellular fragments, derivation, population. It only
	// exists with -p (the hub lives in the web renderer): without a
	// renderer there is no history and no hub — silence.
	if CLI.Export != "" {
		f, err := os.Create(CLI.Export)
		ctx.FatalIfErrorf(err, "failed to create export file")
	
		if err := webui.ExportHistory(f); err != nil {
			ctx.Fatalf("failed to export history: %v\n", err)
		}
	
		if err := f.Close(); err != nil {
			ctx.Fatalf("failed to close export file: %v\n", err)
		}
	
		fmt.Printf("history of the run exported to %s\n", CLI.Export)
	}

	// Web UI hold: the webui server runs in a background goroutine and
	// dies with the process — without this gate the browser loses the
	// stream the moment the run completes. Console runs (-p empty) exit
	// immediately, unchanged.
	if CLI.Web != "" {
		fmt.Printf("Web UI: http://localhost%s (press Enter to stop)\n", CLI.Web)
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
}