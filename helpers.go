// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evocell

import (
	"strconv"  // signature : FormatUint base 36
	"strings"  // argMaxInClass: position-class suffix matching
)

// PositionClasses is the SINGLE SOURCE OF TRUTH of the position
// taxonomy — the ordinal geometry of any sequence-representable world.
//
// COMPLETENESS (by construction): the three classes form a PARTITION
// of the positions of any sample, whatever the world's nature:
//   - textual    : characters of a string ("golden" → g/o initial...);
//   - numeric    : digits of a number ("12345" is a digit sequence);
//   - ontological: symbols of a derivation path (evoGo's production
//                  histories are symbol sequences);
//   - vectorial  : coordinates of a vector, in reading order.
// Every position of a finite sequence is initial, medial or final —
// nothing else exists in the ordinal geometry, so the taxonomy is
// complete for any world whose samples are sequences. Worlds with a
// DIFFERENT geometry (periodic/circular, tree-shaped, continuous)
// would require NEW classes — they are added HERE, and only here:
// allNGrams labels, Consolidate proposes, the audit reads, nobody
// else hard-codes a class name.
//
// PROTOCOL: class names are in ENGLISH, like the grammar's forms —
// they are data shared across the module boundary (profiles travel in
// GeneFragment.Profile), not internal comments.
var PositionClasses = []string{"initial", "medial", "final"}

// MaxMotifSpan is the CEILING of motif granularity: the nucleus
// accumulates the n-grams of every span from 1 to MaxMotifSpan, and
// Consolidate prefers the LONGEST span that keeps its evidence (cf.
// nucleus_grammatical.go). It bounds the combinatorial cost of
// observation: for a sample of L runes, at most L*MaxMotifSpan
// n-grams are weighed, whatever the world.
const MaxMotifSpan = 3

// positionClass returns the position class of index i in a sample of
// nRunes of size `size` (the ordinal partition above). Pure function,
// derived from PositionClasses' contract.
func positionClass(i, end, size int) string {
	
	switch i {
	case 0:
		return "initial"
	case end - size:
		return "final"
	default:
		return "medial"
	}
	
}

// allNGrams generates all n-grams of size `size` extracted from the string 
// `s`. Each n-gram is labeled with its position class (cf. PositionClasses)
// in the format "ngram@class".
//
// Design note: the observation is neutral, with no position being favored 
// a priori.
func allNGrams(s string, size int) []string {
	motifs := make([]string, 0, len(s))

	for i := 0; i+size <= len(s); i++ {
		motifs = append(motifs, s[i:i+size]+"@"+positionClass(i, len(s), size))
	}

	return motifs
}

// assemble concatenates the contributions of the zones in the BNF order 
// of the organ — an organ fragment is an ORDERED assembly, not a mere 
// collection. The order is derived from `o.zones`, which itself  originates 
// from the grammar (`GrammarZoning`): the organ does not reorder anything; 
// it follows the derivation order of the parent non-terminal.
func assemble(fragments map[string]GeneFragment, zones []string) []GeneFragment {
	out := make([]GeneFragment, 0, len(zones))
	
	for _, zone := range zones {
		out = append(out, fragments[zone])
	}
	
	return out
}

// BestFragmentOf returns the fragment with maximum fitness in the area.
func BestFragmentOf(fragments []GeneFragment) GeneFragment {
	best := GeneFragment{}

	for _, f := range fragments {

		if f.Fitness > best.Fitness {
			best = f
		}

	}

	return best
}

// filterOnMotif returns the PERCEPTUAL ALIGNMENT absorption predicate
// (v0.2.0 step 4 — the v0.1.0 honest pass-through becomes real).
//
// The fragment carries only CODONS: resolving them to terminals is the
// HOST's competence, so a strict "content" filter here would be a lie.
// What CAN be compared honestly is the LINEAGE OF KNOWLEDGE: a
// collection fragment (Profile non-empty — the harvest snapshot of a
// learning cell) is absorbed only if it shares at least one motif
// with the receiving nucleus's consolidated profile. Same motif, same
// specialization direction — the fragment speaks the receiving zone's
// language. HGT fragments (Profile empty: horizontal transfer carries
// MATTER, not knowledge) are an honest pass-through: no knowledge, no
// alignment criterion, no discrimination license.
//
// A zone with NO consolidated knowledge (empty motif) has no basis to
// discriminate either: everything passes (perceiving everything is the
// honest default of a zone that has not yet learned).
func filterOnMotif(motif string) func(GeneFragment) bool {

	own := make(map[string]bool)

	for _, m := range strings.Split(motif, "|") {
		
		if m != "" {
			own[m] = true
		}
	}

	if len(own) == 0 {
		return func(GeneFragment) bool { return true }  // nothing learned: no license to refuse
	}

	return func(f GeneFragment) bool {

		if f.Profile == "" {
			return true  // HGT fragment: matter without knowledge passes
		}

		for _, m := range strings.Split(f.Profile, "|") {

			if own[m] {
				return true  // shared motif: same knowledge lineage
			}

		}

		return false  // different lineage: not this zone's language
	}
}

//  --- Heuristic helpers —--

// argMaxInClass returns the dominant candidate among the motifs of ONE
// position class (e.g. all keys "xx@final") and ONE span (the length in
// runes of the motif's sequence — DYNAMIC GRANULARITY, v0.2.0: the map
// mixes spans 1..MaxMotifSpan and the caller probes them separately,
// longest first). Deterministic: ties are broken by lexicographic key
// order, so a re-run of the same corpus proposes the same profile.
// Empty class → ("", 0): absence of evidence, never a fabricated winner.
func argMaxInClass(m map[string]float64, class string, span int) (string, float64) {
	best, w := "", 0.0

	for k, v := range m {

		if !strings.HasSuffix(k, "@"+class) {
			continue
		}

		// key "seq@class": keep only the sequences of THIS span, so
		// that a long motif and its shadow (the short n-grams it
		// contains) never compete within the same election.
		seq, _, _ := strings.Cut(k, "@")
		if len([]rune(seq)) != span {
			continue
		}

		if v > w || (v == w && best != "" && k < best) {
			best, w = k, v
		}

	}

	return best, w
}

// filterOnTerminals constructs the absorption predicate from the
// terminals of the specialization—the raw material is the symbol 
// table, which is read by the hook at the time of differentiation.
func filterOnTerminals(spec ZoneSpec) func(GeneFragment) bool {
	set := make(map[string]bool, len(spec.Terminals))

	for _, t := range spec.Terminals {
		set[t] = true
	}

	return func(f GeneFragment) bool {

		// v0.1.0: filtering based on whether a fragment belongs to the 
		// terminals of the zone (exact resolution of codons → terminals 
		// at the time of integration; the material is ready, the predicate 
		// follows).
		return true

	}
}

// The signature creates a unique, stable identifier based on the sequence 
// of codons in a fragment.
//
// Design choices:
// - Identity depends solely on the SEQUENCE: a toxic motif will have the 
//   same signature regardless of which cell sends it (the origin of the 
//   sender is ignored).
// - 64-bit FNV-1a algorithm (implemented without external libraries): 
//   ensures that the same fragment always yields the same key across 
//   executions, making the code fully testable.
// - Respects codon ORDER: the sequence [1, 2] does not produce the same 
//   key as [2, 1].
// - Compact format (base 36): uses a combination of digits and letters 
//   for readability. With 64 bits, duplicates (collisions) are virtually 
//   impossible over the lifetime of the program.
// - Empty fragment (ε) case: produces a unique signature shared by all empty 
//   fragments (the absence of data is treated as a distinct, singular state).
func signature(f GeneFragment) string {

	const (
		fnvOffset64 uint64 = 14695981039346656037
		fnvPrime64 uint64 = 1099511628211
	)

	h := fnvOffset64

	for _, codon := range f.Codons {

		// Converts the codon into a sequence of bytes (Little-Endian format:
		// least significant bytes first). The conversion to uint64 handles
		// negative numbers via standard, predictable wrap-around.
		v := uint64(codon)

		for i := 0; i < 8; i++ {
			h ^= (v >> (8 * i)) & 0xFF
			h *= fnvPrime64
		}

	}

	return strconv.FormatUint(h, 36)
}