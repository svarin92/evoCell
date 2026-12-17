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

// examples/vocable/main.go - Pilot of the « vocable » project (evoCell
// v0.3.0, roadmap level 1): the plastic nuclei learn the REGULARITIES
// of a French word corpus (vocable.txt, weight = frequency, streamed as
// a morphogen gradient) through a DELIBERATELY FRAGMENTARY grammar
// (fr.bnf: the bare alphabet with accents, no syllable structure, no
// morphology — the language is LEARNED, never encoded). Expected
// emergent profiles: the real French morphology (-tion, -ement, plural
// -s, gender endings) discovered zone by zone, never named anywhere.
//
// The survival target (-t) keeps its Jonas meaning: a SINGLE word as
// the immune curve's optimum, while the corpus nourishes the
// contemplative curve (the zonal profiles). The lexicon-landscape
// evaluator (level 2) and the orchestrator of intentions (level 3)
// will graft onto this pilot through contracts.
//
// SCALE WARNING (level 1 prerequisite): the bath is re-diffused in
// full at each generation (O(corpus × cells × generations)). Start
// with the starter tranche (~250 words); the 1-5k pilot tranche
// requires exposure sampling FIRST.

// Two selectable modes:
// - tissue at-start: the tissue is active from generation 1 (mechanics demo)
// - tissue rescue-at=20: evoGo runs independently until generation 20, then
//   the hook is grafted: the tissue "rescues" a stagnant population (value
//   demo).
var CLI struct {
	File string `arg:"" type:"existingfile" help:"Grammar file (e.g. fr.bnf)."`
	Target string `short:"t" default:"bonheur" help:"Survival target phenotype (one real French word — the immune curve's optimum, cf. Jonas)."`
	Fitness string `short:"f" enum:"target,landscape,neologism,vital" default:"target" help:"Fitness regime. target: proximity to -t (single optimum). landscape: proximity to the nearest real word of -w (level 2: multi-modal lexicon landscape + diversity mechanisms — fitness sharing, capping, stochastic reservoir). neologism: proximity to the nearest real word of -w but attested words score half (level 2bis: creation — lean on the world without resting on it). vital: the orchestrator of intentions (level 3) — the survival curve (creation proximity as in neologism) weighed EQUALLY with the DESIRE curve: the created form carries the morphological profile of -t (its attested 2-3-grams), rhyming with the desire without ever pronouncing it."`
	Generations int `short:"g" default:"0" help:"Total number of generations. 0: evoGo's configured default (config.GENERATIONS, currently 10). The landscape regime typically needs more than the target regime — the pool must LAND on a real word (1.00), not just approach it."`
	Tissue string `short:"c" enum:"off,at-start,rescue" default:"at-start" help:"Tissue regime."`
	RescueAt int `default:"20" help:"Generation at which the rescue hook is grafted."`
	World string `short:"w" default:"vocable.txt" help:"World corpus file: one 'word [weight]' per line (streamed to the plastic nuclei)."`
	Out string `short:"o" default:"." help:"Output directory for tissue.dot and pool.csv."`
	MaxSpan int `short:"n" default:"3" help:"Motif span ceiling (max n of the observed n-grams): 1..3 for variable-granularity validation."`
	Exposure int `short:"x" default:"0" help:"World samples drawn per generation (level-1 exposure sampling, weighted by frequency). 0: full continuous bath (fine for the pilot tranche, required for 1-5k corpora)."`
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

	// The world corpus: loaded ONCE — it feeds both the tissue bath
	// (StreamWorld) and, in landscape mode, the fitness landscape. The
	// landscape regime without a world is a contradiction: the
	// landscape IS the lexicon.
	corpus, freq := readWorld(CLI.World)

	if CLI.Fitness != "target" && len(corpus) == 0 {
		ctx.Fatalf("%s regime requires a world corpus (-w)", CLI.Fitness)
	}

	// Fitness regime and operators. Two regimes in tension (roadmap
	// level 2): the single-target regime (the immune curve's optimum)
	// and the LEXICON-LANDSCAPE regime (proximity to the nearest real
	// word of the world corpus, plus the diversity mechanisms that
	// keep the pool from homogenizing). Everything HOST-side: the
	// module never judges, evoGo receives functions, never intentions.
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

	if CLI.Fitness == "landscape" {

		// Multi-modal landscape: every real word of the corpus is a
		// perfect optimum (1.00). Known bias, documented: the target
		// (-t) still feeds evoGo's TEMPLATE repair of non-coding
		// individuals, whose shape coercion orients toward the
		// target's LENGTH — keep the target's length at the tranche
		// median (7 for the 5-9 letters of vocable_2k) to stay honest.
		fitnessFunc = NewLandscape(corpus, evaluator.NewFitness(CLI.Target))

		selectionFunc = func(individuals []IIndividual, tournamentSize int) []IIndividual {
			return SharedTournamentSelection(individuals, tournamentSize)
		}

		replacementFunc = func(newIndividuals, oldIndividuals []IIndividual, eliteSize int) []IIndividual {
			return DiverseGenerationalReplacement(newIndividuals, oldIndividuals, eliteSize)
		}
	}

	// Neologism regime (roadmap level 2bis): CREATION. The world is a
	// springboard, never a destination: an attested word scores half
	// its proximity (an exact word: 0.50 — the echo), a non-attested
	// neighbour scores in full (~0.86 at distance 1 of a 7-letter
	// word), so the gradient points OFF the basins' centres. The same
	// diversity mechanisms keep the pool from homogenizing on ONE
	// néologisme — the cap and the reservoir are what leave the pool
	// free to create SEVERAL forms beside the world.
	if CLI.Fitness == "neologism" {

		fitnessFunc = NewNeologism(corpus, evaluator.NewFitness(CLI.Target))

		selectionFunc = func(individuals []IIndividual, tournamentSize int) []IIndividual {
			return SharedTournamentSelection(individuals, tournamentSize)
		}

		replacementFunc = func(newIndividuals, oldIndividuals []IIndividual, eliteSize int) []IIndividual {
			return DiverseGenerationalReplacement(newIndividuals, oldIndividuals, eliteSize)
		}
	}

	// Vital regime (roadmap level 3): the ORCHESTRATOR OF INTENTIONS.
	// The substitution of the target word: -t is no longer a string to
	// copy but the NAME OF THE DESIRE — the fundamental desire to be
	// in the world, which is not a desire for any object of the
	// world. The desire gives its MORPHOLOGICAL PROFILE (attested
	// 2-3-grams), never its letters; the pool creates néologismes
	// that CARRY the desire's family without pronouncing it. Two
	// curves weighed equally, never merged: life sustains itself
	// (creation proximity), the desire orients (profile affinity).
	// Same diversity mechanisms — the desire must not found a
	// monoculture either.
	if CLI.Fitness == "vital" {

		fitnessFunc = NewOrchestratedFitness(CLI.Target, corpus, evaluator.NewFitness(CLI.Target))

		selectionFunc = func(individuals []IIndividual, tournamentSize int) []IIndividual {
			return SharedTournamentSelection(individuals, tournamentSize)
		}

		replacementFunc = func(newIndividuals, oldIndividuals []IIndividual, eliteSize int) []IIndividual {
			return DiverseGenerationalReplacement(newIndividuals, oldIndividuals, eliteSize)
		}
	}

	// Tissue configuration.
	// Generation budget: evoGo's SearchLoop already RECEIVES the count as
	// a parameter — the const in the alias was the only thing freezing it.
	// -g 0 keeps the engine's configured default; the landscape regime
	// budgets more (the pool must LAND on a real word, not approach it).
	generations := CLI.Generations
	if generations <= 0 {
		generations = Generations
	}

	cfg := config.Config{
		Cells: 50,  // Cells: free cardinality (cf. flow, not identity)

		// Annealing horizon = the run's generation budget: the
		// membranes must SEAL by the end of the run, not stay porous
		// because a hardcoded 100 never elapsed (the pilot previously
		// annealed over 100 while running 10 — the tissue never
		// reached its exploitation phase).
		MaxGenerations: generations,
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

		// Exposure sampling (level 1): with a 1-5k corpus the full
		// bath re-diffuses at O(corpus × cells × generations); -x k
		// delivers renewed per-generation draws instead. 0 keeps the
		// full bath (correct for the ~150-word pilot tranche).
		ExposurePerGeneration: CLI.Exposure,
	}

	// The Tissue and Pool Observer.
	obs := renderer.NewObserver(cfg)
	obs.Start()
	defer obs.Stop()

	// The hook: the ONLY hybridization line. It attaches to the Genomizer
	// OF the population (nil-safe pass-through on the evoGo side).
	hook := evogo.NewHook(cfg, obs)

	// The world's corpus: the environment of the cells — a tranche of the
	// French lexicon (weight = frequency). Streamed BEFORE the search: the
	// hook buffers the samples until the tissue is seeded (nil-safe), then
	// diffuses them like a morphogen gradient, so the plastic nuclei can
	// extract regularities (the morphology the corpus CARRIES, never
	// named) from the very first generation. ⚠ This is the WORLD, never
	// the TARGET: the evaluator's goal never transits through this channel.
	if CLI.Tissue != "off" {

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

	// Landscape, neologism and vital regimes (levels 2, 2bis and 3):
	// the ncrna rung keeps a PLURAL ANTIBODY. The built-in template
	// (single-target shape) would be an intention leak toward ONE
	// optimum the landscape may refuse to attest (observed: the pool
	// trapped in the target's basin at ~0.85); disconnecting the rung
	// would amputate the cascade (observed: zero ncrna). The honest
	// fix: per-individual template steered toward the NEAREST REAL
	// WORD of the world — the rung stays alive, only its direction
	// becomes multi-modal. The immune cascade keeps every rung (ncrna,
	// lymphocytes, enzymes, acquired); the repairs follow the world,
	// never the intention. In the neologism regime the repaired word
	// is the world's echo (0.50): survivable mediocrity, and a single
	// mutation beside it is the winning move. In the VITAL regime the
	// cascade still follows the WORLD (repair toward readability):
	// the desire orients through selection, never through repair —
	// the orchestrator desires, the antibody heals.
	if CLI.Fitness != "target" {
		opts = append(opts, ge.WithTemplate(NewLandscapeTemplate(corpus)))
	}

	// Optional web UI (evoGo's webui): -p ':8080' serves the SSE stream
	// and the archived replay. The renderer carries the cellular
	// fragments too (ICellularFragmentRenderer, asserted by the GE).
	if CLI.Web != "" {
		opts = append(opts, ge.WithRendererFor(webui.ServerRendererFor(CLI.Web)))
	}

	bestEver, err := ge.SearchLoop(
		generations,      // Total number of generations (-g, engine default at 0)
		PopulationSize,   // Population size
		grammar,          // Grammar used to generate individuals
		CLI.Target,       // Survival target to be reached (the immune optimum)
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