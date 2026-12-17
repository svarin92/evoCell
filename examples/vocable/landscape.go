// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license that can be
// found in the LICENSE file.
package main

// landscape.go — level 2 of the vocable → conversation roadmap: the
// LEXICON-LANDSCAPE fitness regime and the DIVERSITY mechanisms that
// keep it from collapsing onto a single word. Everything here is HOST
// code: the module (evoCell) never judges — fitness, selection and
// replacement reach evoGo only through its function contracts, exactly
// like the target regime. The landscape has THOUSANDS of perfect
// optima (every real word scores 1.00): without the diversity
// mechanisms, the acquired immunity homogenizes the pool toward one
// of them (proven: -x 60 frozen at 0.99, average 0.99 ± 0.000 — the
// mirror of the original golden monoculture).

import (
	"math"
	"math/rand"
	"sort"

	"github.com/svarin92/evoGo/evaluator"
	"github.com/svarin92/evoGo/interfaces"
)

// Diversity mechanism budgets (landscape regime). Cap: at most a
// quarter of the population may share the same phenotype after
// replacement. Reservoir: two uniformly random survivors keep an
// exploratory memory that selection pressure cannot erase.
const (
	landscapeCapPerPhenotype = 5 // 25% of PopulationSize (20)
	landscapeReservoirSize   = 2
)

// levenshtein computes the standard edit distance between two
// strings, over RUNES — an accented letter is ONE letter, never three
// bytes (the fr.bnf alphabet includes é è ê à â î ï ô ö ù û ü ë).
func levenshtein(a, b string) int {

	ra, rb := []rune(a), []rune(b)

	prev := make([]int, len(rb)+1)
	curr := make([]int, len(rb)+1)

	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(ra); i++ {

		curr[0] = i

		for j := 1; j <= len(rb); j++ {

			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}

			// Deletion, insertion, substitution.
			curr[j] = minInt(curr[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}

		prev, curr = curr, prev
	}

	return prev[len(rb)]
}

func minInt(a, b, c int) int {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

// phenotypeOf extracts the string form of an individual's phenotype.
// A non-string phenotype (numeric organism, nil) reads as "": it will
// score 0 in the landscape — honest silence, never a panic.
func phenotypeOf(ind interfaces.IIndividual) string {

	if s, ok := ind.GetPhenotype().(string); ok {
		return s
	}

	return ""
}

// NewLandscape builds the lexicon-landscape fitness function: proximity
// to the NEAREST REAL WORD of the world corpus. fitness = 1 - d/maxlen
// with d the normalized edit distance to the closest corpus word — a
// phenotype that IS a real word scores 1.00, whichever word it is:
// multi-modal by construction. The evaluator's target never travels
// through this channel (the target-hygiene axiom is trivially kept:
// the landscape judges by the world alone). O(pop × lexicon) per
// generation: trivial at 2.6k words; an n-gram index is the
// documented optimization if the lexicon grows.
//
// VALIDITY PRECEDES FITNESS: the world's alphabet is the letter
// inventory of the corpus itself; a phenotype carrying runes OUTSIDE
// that inventory (garbage bytes of failed derivations) is UNREADABLE
// by the world — honest verdict 0, never a near-miss score (the
// observed pathology: a corrupted "ap\x1c%celer" scored 0.86 by raw
// distance to "appeler", crowding out clean individuals and starving
// the repair rung of its patients).
//
// The binder is evoGo's OWN fitness function (target regime): its
// Evaluate attaches the ORGANISM to the individual as a side effect
// (DoEvaluate, step 5), and the whole immune cascade depends on that
// organism — the template repair rung (ncrna) reads it in DoFormat.
// Bypassing the binder starved the first rung of the cascade
// (observed: 200 × "no organism associated with the individual",
// zero template repairs). The target fitness the binder computes
// here is DISCARDED: the landscape judge overrides it right after.
// PARTIALITY: the organism's internal fitness still carries the
// target-match value — a documented inconsistency, harmless to
// every corrector that asks the INDIVIDUAL (ind.SetFitness), the
// only honest judge being the landscape.
func NewLandscape(corpus []string, binder func(interfaces.IIndividual) float64) func(interfaces.IIndividual) float64 {

	words := make([]string, len(corpus))
	copy(words, corpus)

	// The world's alphabet: every rune the corpus actually uses.
	alphabet := make(map[rune]bool)
	for _, w := range words {
		for _, r := range w {
			alphabet[r] = true
		}
	}

	return func(ind interfaces.IIndividual) float64 {

		// 1. Delegate to evoGo's evaluator: attaches the organism
		//    (the immune cascade's requirement). Target fitness
		//    computed here is immediately overridden below.
		binder(ind)

		ph := phenotypeOf(ind)
		if len(ph) == 0 {
			ind.SetFitness(0)
			return 0
		}

		// 2. Validity precedes fitness: unreadable phenotypes get
		//    the honest zero (the repair rung owns them).
		for _, r := range ph {
			if !alphabet[r] {
				ind.SetFitness(0)
				return 0
			}
		}

		best := 0.0

		for _, w := range words {

			n := len([]rune(ph))
			if len([]rune(w)) > n {
				n = len([]rune(w))
			}

			f := 1 - float64(levenshtein(ph, w))/float64(n)
			if f > best {
				best = f
			}

			// An exact real word cannot be beaten: early exit.
			if best >= 1.0 {
				break
			}
		}

		// 3. The landscape verdict is the only one the individual
		//    carries forward.
		ind.SetFitness(best)
		return best
	}
}

// NewNeologism builds the level-2bis CREATION fitness: proximity to
// the nearest real word of the world, MINUS the reward of exact
// repetition. An ATTESTED phenotype (a word OF the corpus) scores
// HALF its proximity (an exact word: 0.50 — the world's echo, not a
// creation); a NON-attested but readable phenotype scores its FULL
// proximity (a distance-1 neighbour of a 7-letter word: ~0.86). The
// gradient therefore points OFF the basins' centres: the pool must
// LEAN on the world without RESTING on it — the lexicon is a
// springboard, never a destination.
//
// The exact-word factor is 0.5, deliberately NOT 0: the plural
// antibody (NewLandscapeTemplate) still repairs sick individuals
// toward the NEAREST REAL WORD, and a zero would make every repair a
// corpse — the world's correction must be survivable (mediocre, not
// fatal) for the immune cascade to keep its patients alive while a
// single mutation away from the attested form becomes the winning
// move. Same structure, alphabet gate and binder delegation as the
// landscape (VALIDITY PRECEDES FITNESS; the binder attaches the
// organism the cascade depends on). Known bias, documented: longer
// corpus words give their distance-1 neighbours higher proximity
// (1-1/n), so the pool drifts toward the long basins first.
func NewNeologism(corpus []string, binder func(interfaces.IIndividual) float64) func(interfaces.IIndividual) float64 {

	words := make([]string, len(corpus))
	copy(words, corpus)

	attested := make(map[string]bool, len(words))
	for _, w := range words {
		attested[w] = true
	}

	// The world's alphabet: every rune the corpus actually uses.
	alphabet := make(map[rune]bool)
	for _, w := range words {
		for _, r := range w {
			alphabet[r] = true
		}
	}

	return func(ind interfaces.IIndividual) float64 {

		// 1. Delegate to evoGo's evaluator: attaches the organism
		//    (the immune cascade's requirement), as in the landscape.
		binder(ind)

		ph := phenotypeOf(ind)
		if len(ph) == 0 {
			ind.SetFitness(0)
			return 0
		}

		// 2. Validity precedes fitness: unreadable phenotypes get
		//    the honest zero (the repair rung owns them).
		for _, r := range ph {
			
			if !alphabet[r] {
				ind.SetFitness(0)
				return 0
			}
		
		}

		best := 0.0

		for _, w := range words {

			n := len([]rune(ph))
			if len([]rune(w)) > n {
				n = len([]rune(w))
			}

			f := 1 - float64(levenshtein(ph, w))/float64(n)
			if f > best {
				best = f
			}

			// An exact real word cannot be beaten by proximity:
			// early exit (the attestation factor applies below).
			if best >= 1.0 {
				break
			}
		
		}

		// 3. The creation verdict: attestation is a glass ceiling.
		//    Repeating the world scores half; creating beside it
		//    scores in full.
		if attested[ph] {
			best *= 0.5
		}

		ind.SetFitness(best)
		return best
	}
}

// SharedTournamentSelection mirrors evoGo's tournament selection, but
// competes on SHARED fitness: each individual's fitness is divided by
// 1 + the number of its EXACT PHENOTYPIC TWINS in the pool. ⚠ The
// sharing radius is the IDENTITY, not the edit-distance-1 basin: a
// distance-1 radius punishes the FINAL step of convergence — landing
// on a real word means sharing its score with the very near-misses
// that surround it (observed: 1.0/(1+n) < 0.86, so the pool rationally
// hovered at one substitution for 41 generations). Monoculture
// defence does not need the basin: the CAP already bounds exact
// duplicates, and twins sharing their score suffices to prevent a
// single phenotype from sweeping the tournaments.
func SharedTournamentSelection(population []interfaces.IIndividual, tournamentSize int) []interfaces.IIndividual {

	// Shared fitness: computed once per selection call. Neighbour =
		// exact phenotypic twin (identity radius, cf. the comment above).
	shared := make([]float64, len(population))

	for i, ind := range population {

		ph := phenotypeOf(ind)
		twins := 0

		for j, other := range population {

			if j == i {
				continue
			}

			if phenotypeOf(other) == ph {
				twins++
			}
		
		}

		shared[i] = ind.GetFitness() / (1 + float64(twins))
	}

	// The tournament itself: same structure as the baseline operator —
	// tournamentSize RANDOM draws, the best shared fitness wins. ⚠ The
	// first draw must be random too: a fixed seed index (winner := 0)
	// makes the same individual win every tournament whenever it ranks
	// first, and Step's AreAllIndividualsIdentical guard then freezes
	// the population FOREVER (all parents identical = no generation).
	if tournamentSize < 1 {
		tournamentSize = 1
	}

	selected := make([]interfaces.IIndividual, 0, len(population))

	for len(selected) < len(population) {

		winner := rand.Intn(len(population))
		for k := 1; k < tournamentSize; k++ {

			candidate := rand.Intn(len(population))
			if shared[candidate] > shared[winner] {
				winner = candidate
			}
		}

		selected = append(selected, population[winner])
	}

	return selected
}

// DiverseGenerationalReplacement mirrors evoGo's elitist generational
// replacement, extended by the two remaining diversity mechanisms:
//
//   - STOCHASTIC RESERVOIR: landscapeReservoirSize uniformly random
//     individuals of the pre-cap pool survive regardless of fitness —
//     the exploratory memory that selection pressure cannot erase.
//     They are drawn first and exempt from the cap: luck is not
//     fitness, and a reservoir that could be capped away would be no
//     reservoir at all.
//
//   - CAPPING: at most landscapeCapPerPhenotype survivors may share
//     the same phenotype — the excess is dropped, in fitness order.
//     The best word of the pool may dominate, but never annex it.
func DiverseGenerationalReplacement(newPop, oldPop []interfaces.IIndividual, eliteSize int) []interfaces.IIndividual {

	// The baseline: sort both, keep the elites of the old population,
	// truncate to the old size (the evoGo contract, unchanged).
	sort.Slice(oldPop, func(i, j int) bool {
		return oldPop[i].GetFitness() > oldPop[j].GetFitness()
	})
	sort.Slice(newPop, func(i, j int) bool {
		return newPop[i].GetFitness() > newPop[j].GetFitness()
	})

	pool := make([]interfaces.IIndividual, 0, len(oldPop)+eliteSize)
	pool = append(pool, newPop...)

	for i := 0; i < eliteSize && i < len(oldPop); i++ {
		pool = append(pool, oldPop[i].Copy())
	}

	sort.Slice(pool, func(i, j int) bool {
		return pool[i].GetFitness() > pool[j].GetFitness()
	})

	if len(pool) > len(oldPop) {
		pool = pool[:len(oldPop)]
	}

	if len(pool) == 0 {
		return pool // honest silence: nothing to replace with
	}

	// Stochastic reservoir: distinct uniform draws, marked by index.
	reservoir := make(map[int]bool, landscapeReservoirSize)
	for len(reservoir) < landscapeReservoirSize && len(reservoir) < len(pool) {
		reservoir[rand.Intn(len(pool))] = true
	}

	// Capping by exact phenotype, in fitness order; the reservoir
	// survives unconditionally. ⚠ The replacement contract is a
	// CONSTANT-SIZE population: the capped excess (dropped) refills
	// the freed slots in fitness order — honest degradation (a
	// short-lived cap breach is better than a shrinking pool;
	// observed: 20 → 16 in eleven generations).
	counts := make(map[string]int)
	capped := make([]interfaces.IIndividual, 0, len(pool))
	dropped := make([]interfaces.IIndividual, 0)

	for i := range pool {

		ph := phenotypeOf(pool[i])

		if reservoir[i] {
			capped = append(capped, pool[i])
			continue
		}

		if counts[ph] < landscapeCapPerPhenotype {
			counts[ph]++
			capped = append(capped, pool[i])
		} else {
			dropped = append(dropped, pool[i])
		}
	
	}

	// Refill: the dropped excess rejoins, in fitness order (the pool
	// is sorted, so dropped preserves it), until the population is
	// whole again. The cap is a SELECTION pressure, not a population
	// amputation.
	for _, ind := range dropped {

		if len(capped) >= len(oldPop) {
			break
		}

		capped = append(capped, ind)
	}

	return capped
}

// NewLandscapeTemplate builds the PLURAL ANTIBODY of the ncrna repair
// rung in landscape regime: the rung stays ALIVE (never disconnected —
// amputating the cascade to save the regime is not an option), but
// its template is per-INDIVIDUAL: the NEAREST REAL WORD of the corpus,
// the closest attested form the world shows this sick individual.
// Where the target regime has ONE antibody (the target's shape), the
// landscape regime has thousands — one per basin. TemplateFuncs are
// cached per word (evoGo builds them from the target string; the
// corpus holds 2.6k — lazily, one per word ever needed).
func NewLandscapeTemplate(corpus []string) interfaces.TemplateFunc {

	words := make([]string, len(corpus))
	copy(words, corpus)

	cache := make(map[string]interfaces.TemplateFunc)

	return func(ind interfaces.IIndividual) bool {

		ph := phenotypeOf(ind)
		if len(ph) == 0 {
			return false // honest silence: no readable shape to steer toward
		}

		// The antibody for THIS individual: the nearest real word,
		// judged by the same normalized distance as the fitness.
		bestWord := ""
		bestScore := math.Inf(-1)

		for _, w := range words {

			n := len([]rune(ph))
			if len([]rune(w)) > n {
				n = len([]rune(w))
			}

			s := 1 - float64(levenshtein(ph, w))/float64(n)
			if s > bestScore {
				bestScore = s
				bestWord = w
			}

			if bestScore >= 1.0 {
				break // already a real word: the closest form is itself
			}
	
		}

		if bestWord == "" {
			return false
		}

		tf, ok := cache[bestWord]
		if !ok {
			tf = evaluator.NewTemplate(bestWord)
			cache[bestWord] = tf
		}

		return tf(ind)
	}
}
