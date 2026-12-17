// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license that can be
// found in the LICENSE file.
package main

// orchestrator.go — level 3 of the vocable → conversation roadmap: the
// ORCHESTRATOR OF INTENTIONS, host-side as always (the module never
// judges, evoGo receives functions, never desires). The substitution
// of the target word: « bonheur » is no longer a STRING to copy (the
// archer's regime, proximity by edit distance) but the NAME OF THE
// DESIRE — the fundamental desire to BE in the world, which is not a
// desire for any object OF the world (Jonas: the intention is a late
// product of life in a known world). Formally the desire never gives
// its letters: it gives its MORPHOLOGICAL PROFILE — the 2-3-grams of
// its name, FILTERED by those the world attests itself (eur in
// honneur and docteur, on in question...). The desire therefore
// speaks ONLY the language the world has already taught: the pool is
// rewarded for creating néologismes that CARRY THE DESIRE'S FAMILY
// without ever pronouncing the desire. Rhyming with bonheur, never
// saying it.

import (
	"strings"

	"github.com/svarin92/evoGo/interfaces"
)

// Orchestrator weights: the survival curve (creation proximity, as in
// the neologism regime) and the desire curve (profile affinity) weigh
// equally — life sustains itself, the desire orients; neither
// replaces the other.
const (
	orchestratorSurvivalWeight = 0.5
	orchestratorDesireWeight   = 0.5

	// Echo factors (glass ceilings, cf. the neologism regime).
	// An attested word: half — the world's echo, not a creation.
	// The desire's NAME: half — PRONOUNCING the name of the desire is
	// not LIVING it (without this factor the raw string would win by
	// affinity alone, and we would have built an archer after all).
	orchestratorEchoFactor  = 0.5
	orchestratorNameFactor  = 0.5

	// Profile granularity: the desire leaks its 2-3-grams only (a
	// 1-gram profile would leak the bare alphabet — the world already
	// knows every letter; the desire's identity starts at the pair).
	profileMinLen = 2
	profileMaxLen = 3
)

// desireProfile extracts the morphological profile of the desire's
// name: its 2-3-grams, KEPT ONLY IF ATTESTED by the world corpus (at
// least one corpus word carries the gram). Unattested grams are
// dropped: the desire never speaks a language the world has not
// taught. An empty profile is honest silence — the fitness degrades
// to the pure creation regime (survival alone, desire weight
// carried as zeros).
func desireProfile(desire string, corpus []string) map[string]bool {

	profile := make(map[string]bool)

	for n := profileMinLen; n <= profileMaxLen && n <= len(desire); n++ {

		for i := 0; i+n <= len(desire); i++ {

			gram := desire[i : i+n]
			
			if profile[gram] {
				continue
			}

			for _, w := range corpus {
			
				if strings.Contains(w, gram) {
					profile[gram] = true
					break
				}
			
			}
		}

	}

	return profile
}

// desireAffinity measures how much of the desire's profile a
// phenotype carries: the fraction of the attested grams present in
// the phenotype. A word of the desire's family (it rhymes, it
// borrows its morphology) approaches 1.0; a word foreign to the
// family approaches 0.0 — the survival curve alone keeps it alive,
// the desire simply does not orient toward it.
func desireAffinity(ph string, profile map[string]bool) float64 {

	if len(profile) == 0 {
		return 0 // honest silence: no attested profile to carry
	}

	carried := 0
	
	for gram := range profile {
	
		if strings.Contains(ph, gram) {
			carried++
		}
	
	}

	return float64(carried) / float64(len(profile))
}

// NewOrchestratedFitness builds the level-3 VITAL fitness: the
// orchestrator weighs TWO curves that never merge —
//
//   - SURVIVAL (creation proximity, exactly the neologism regime:
//     lean on the world without resting on it, attested words score
//     half);
//   - DESIRE (profile affinity: the created form CARRIES the
//     morphological family of the desire's name, filtered by the
//     world's own attestations).
//
// The binder delegation, the alphabet gate (VALIDITY PRECEDES
// FITNESS) and the world echo factor are structurally identical to
// the neologism regime — the orchestrator is built ON TOP of the
// creation regime, it does not replace it (life sustains itself, the
// desire orients). The desire's exact name scores half overall:
// pronouncing the name is not living the desire.
func NewOrchestratedFitness(desire string, corpus []string, binder func(interfaces.IIndividual) float64) func(interfaces.IIndividual) float64 {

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

	profile := desireProfile(desire, words)
	
	return func(ind interfaces.IIndividual) float64 {

		// 1. Delegate to evoGo's evaluator: attaches the organism
		//    (the immune cascade's requirement), as ever.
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

		// 3. The survival curve: creation proximity (the
		//    neologism regime's core, duplicated deliberately — a
		//    partial intervention does not refactor validated code).
		survival := 0.0
	
		for _, w := range words {

			n := len([]rune(ph))
	
			if len([]rune(w)) > n {
				n = len([]rune(w))
			}

			f := 1 - float64(levenshtein(ph, w))/float64(n)
	
			if f > survival {
				survival = f
			}

			// An exact real word cannot be beaten by proximity:
			// early exit (the echo factor applies below).
			if survival >= 1.0 {
				break
			}
	
		}

		// The world's echo is survivable mediocrity, not a win.
		if attested[ph] {
			survival *= orchestratorEchoFactor
		}

		// 4. The desire curve: profile affinity of the created form.
		desireCurve := desireAffinity(ph, profile)

		// 5. The orchestrator's verdict: neither curve replaces the
		//    other. Pronouncing the desire's NAME is not living it:
		//    the name's echo scores half overall.
		fitness := orchestratorSurvivalWeight*survival + orchestratorDesireWeight*desireCurve

		if ph == desire {
			fitness *= orchestratorNameFactor
		}

		ind.SetFitness(fitness)
		return fitness
	}
}
