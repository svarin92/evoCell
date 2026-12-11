// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evocell

import (
	"strings" // Consolidate: joining the per-class dominant motifs
)

// nucleus_grammatical.go — the generic implementation of the nucleus.

/* ImmuneNucleus */

// ImmuneNucleus: a core that delegates its filtering process to an "immune 
// memory." Directly bio-inspired: a B-lymphocyte only retains an antigen 
// recognized by its own antibodies—in this context, a fragment is only 
// absorbed if it resembles a pattern that has "succeeded" (a library of 
// patterns) and does not resemble any toxic pattern (failedPatterns).
type ImmuneNucleus struct {
    delegate *NucleusGrammatical
    immune *ImmuneSystem
}

func (n *ImmuneNucleus) Zone() ZoneSpec { return n.delegate.Zone() }
func (n *ImmuneNucleus) Express(c []int) []int { return n.delegate.Express(c) }
func (n *ImmuneNucleus) NonTerminal() string { return n.delegate.NonTerminal() }
func (n *ImmuneNucleus) MutateRate() float64 { return n.delegate.MutateRate() }

func (n *ImmuneNucleus) CanAbsorb(f GeneFragment) bool {

    // 1. The delegate filters by non-terminal and profile.
    if !n.delegate.CanAbsorb(f) {
        return false
    }

    // 2. Immunity makes the call: the rejection of a known toxic motif is 
    // anticipated (the antibody neutralizes BEFORE infection). Conversely, 
    // a motif that has succeeded facilitates uptake (success begets success).
    return n.immune.VouchesFor(f)
}

/* NucleusGrammatical */

// NewNucleusGrammatical builds a grammatical nucleus from its ZoneSpec
// (data read from the current BNF — no category is hard-coded). The
// learning maps MUST be initialized here: Observe/Consolidate write to
// them, and a nil map would panic on the first write (deferred, sneaky).
func NewNucleusGrammatical(spec ZoneSpec) *NucleusGrammatical {
	return &NucleusGrammatical{
		spec:      spec,
		motifFreq: make(map[string]float64),
	}
}

type NucleusGrammatical struct {
	spec ZoneSpec  // data from the current grammar

	// Profile predicate, constructed from the specialization endpoints 
	// (filtering is a derived piece of data, not a typed behavior). 
	// Nil = basic filtering.
	profileFilter func(GeneFragment) bool

	// --- Learning Core (IPlasticNucleus) ---
	
	// Stores form (morphological) statistics derived from the perception 
	// of the environment.  Raw, internal data remains private (variables 
	// in lowercase). Only consolidated knowledge is shared externally via 
	// the profile (LearnedProfile).
	samples int  // samples ingested
	totalWeight float64  // observed cumulative weight
	motifFreq map[string]float64  // motif "seq@position" → weighted frequency

	// consolidatedSupport: the evidence (mean of the members' relative
	// supports) of the last profile CONSOLIDATED by phase 2. It is the
	// conjecture's evidence at proposal time — frozen there, so that
	// further observations cannot silently rewrite the evidence of an
	// already-proposed knowledge.
	consolidatedSupport float64

	// gloss: the category NAME posed by a refinement command (the
	// host's morphological vocabulary — evoGo's discovery glosses).
	// Separate field from spec.Profile (the learned motif label): the
	// command vocabulary and the perception vocabulary must never
	// overwrite each other.
	gloss string

	// --- Zone-filtered perception (receptor specificity, v1.3.1) ---

	// terminalSet: the zone's terminal CHARACTER alphabet, cached on
	// first observation (built from ZoneSpec.Terminals). Nil = not yet
	// built. The nucleus only binds motifs whose matter it can express.
	terminalSet map[rune]bool
	// perceptive: false when the zone has NO known terminals — the
	// nucleus then perceives everything (a zone without an alphabet
	// has no license to be blind; honest default, documented).
	perceptive bool
}

// CanAbsorb derives the predicate from the TERMINALS of the specialization —
// a fragment is relevant if it produces at least one terminal that the zone 
// can produce. No categories are hard-coded: with letter.bnf, a "vowel" cell 
// retains only material that derives into a, e, i, o, u — because the TABLE 
// says so, and not because an AlphabetNucleus type enumerates them.
func (n *NucleusGrammatical) CanAbsorb(f GeneFragment) bool {

	if n.profileFilter != nil {
		return n.profileFilter(f)
	}

	return true  // basic filtering: relevant to the non-terminal
}

func (n *NucleusGrammatical) Express(codons []int) []int { return codons }

// MutateRate defines a moderate mutation of the grammatical domain.
func (n *NucleusGrammatical) MutateRate() float64 { return 0.02 }

func (n *NucleusGrammatical) NonTerminal() string { return n.spec.NonTerminal }

func (n *NucleusGrammatical) Zone() ZoneSpec { return n.spec }

// --- Perception: IPlasticNucleus (Local, Unsupervised Learning) ---
//
// Role: The 'Observe' method ingests a sample from the environment and
// updates the heuristic for its local zone.
//
// Bio-inspiration: Much like B-lymphocytes that refine their antibodies
// through clonal selection upon exposure to antigens, the nucleus adjusts 
// its profile through iterative exposure to morphological regularities.
//
// Unsupervised Mechanism: No external labeling is required; the statistical
// distribution guides the emergence of structures. Recurring n-grams at a
// position become candidate REGULARITIES — the tissue never names them:
// category names (evoGo's morphological glosses, human readings) are posed
// by the HOST after the fact, never by the observation.

// Sufficient heuristic thresholds, without which profiles cannot emerge. 
// A rare regularity does not constitute knowledge.
const (
	MinSamplesForProfile = 30    // minimum samples before consolidation
	MinProfileSupport    = 0.15  // minimum relative support of the dominant n-gram
)

// --- EPISTEMOLOGY: The heuristic does NOT KNOW what it is looking for.
// Prohibit a priori categories (evoGo's glosses, human morphological
// names) during the observation phase: searching for final n-grams is
// already asserting that the morphological world is made of suffixes —
// a category established BEFORE observation.
//
// The discipline is twofold:
//  1. IDENTIFY: accumulate n-grams across ALL positions (initial, medial,
//     final — cf. PositionClasses, the complete ordinal partition),
//     weighted.
//  2. PROPOSE: a regularity = (n-gram, dominant position) above
//     thresholds. The class is part of the proposal; the CATEGORY NAME
//     is never posited here — it is glossed by the host afterwards.
//
// Immunological analogy:
// The immune system recognizes patterns without knowing the concept of
// "virus"; we label its discoveries after the fact. The consolidated
// profile is the PATTERN ("en@final"), not a label.

// Observe - phase 1: accumulate material (no decision here).
func (n *NucleusGrammatical) Observe(sample WorldSample) {

	if sample.Text == "" {
		return
	}

	n.samples++
	n.totalWeight += sample.Weight

	// All n-grams of length 2, at ALL their positions: the position is part 
	// of the observation, not the hypothesis.
	//
	// RECEPTOR SPECIFICITY (zone-filtered perception, v1.3.1): the
	// nucleus only binds the motifs its zone can EXPRESS — an n-gram
	// is accumulated only if every character of its sequence belongs
	// to the zone's terminal alphabet (ZoneSpec.Terminals). A vowel
	// nucleus does not learn "go@initial" (it cannot produce 'g');
	// a consonant nucleus does not learn "en@final" (it cannot produce
	// 'e'). Positions remain those of the SAMPLE (the world's
	// structure is never reinterpreted), only the matter is filtered.
	//
	// A zone with NO known terminals perceives everything (graceful
	// default: without an alphabet, no discrimination is honest).
	//
	// Consequence for the audit: profiles become ZONE-SPECIFIC — the
	// localization criterion of the emerging forms (each enzyme
	// attributed to the zones that can express it) becomes satisfiable.
	// The support keeps its meaning: the share of the zone's EXPOSURE
	// (totalWeight) carrying the motif.
	for _, m := range allNGrams(sample.Text, 2) {
		if !n.expressible(m) {
			continue  // this motif is not of this zone's matter
		}
		n.motifFreq[m] += sample.Weight  // key « seq@position »
	}

}

// expressible reports whether every character of the motif's sequence
// belongs to the zone's terminal alphabet. The alphabet is cached on
// first use (a set built from ZoneSpec.Terminals — the characters of
// each terminal, since n-grams are character-based; a multi-character
// terminal contributes all its characters). An EMPTY alphabet accepts
// everything: no knowledge of the alphabet is no license to be blind.
func (n *NucleusGrammatical) expressible(motif string) bool {
	if n.terminalSet == nil {
		n.terminalSet = make(map[rune]bool)
		for _, t := range n.spec.Terminals {
			for _, r := range t {
				n.terminalSet[r] = true
			}
		}
		n.perceptive = len(n.terminalSet) > 0
	}

	if !n.perceptive {
		return true // no alphabet: graceful default, perceive everything
	}

	at := strings.Index(motif, "@")
	if at < 0 {
		return false // malformed motif: honest refusal
	}
	for _, r := range motif[:at] {
		if !n.terminalSet[r] {
			return false
		}
	}
	return true
}

// Consolidate - phase 2: proposes categories. It is called after each
// observation: the regularities (one per position class) that exceed
// the thresholds become the profile of the zone. Each proposed category
// is DERIVED from the dominant position class of its observed pattern.
func (n *NucleusGrammatical) Consolidate() {

	if n.samples < MinSamplesForProfile {
		return  // insufficient material: do not speculate based on nothing
	}

	// v1.3.1 — CONSOLIDATION BY POSITION CLASS. The former body proposed
	// only the single GLOBAL argMax motif: on a corpus where "en@final"
	// dominates, a genuine initial regularity ("go@initial" from
	// golden/gold/...) could NEVER surface — the initial form was
	// structurally invisible. This was even an infidelity to the
	// epistemology above: IDENTIFY accumulates ALL positions, so
	// PROPOSE must consider EACH position class. The consolidated
	// profile is the SET of the per-class dominants (cf. PositionClasses)
	// that EACH exceed
	// MinProfileSupport, joined by "|". No class above the threshold →
	// no proposal (honest silence). Classes with no observation stay
	// absent — absence of evidence is not a zero.
	classes := PositionClasses  // single source of truth (helpers.go)
	motifs := make([]string, 0, len(classes))
	supports := make([]float64, 0, len(classes))

	for _, class := range classes {
		motif, freq := argMaxInClass(n.motifFreq, class)

		if motif == "" || freq/n.totalWeight < MinProfileSupport {
			continue  // this class has no regularity worth knowledge
		}

		motifs = append(motifs, motif)
		supports = append(supports, freq/n.totalWeight)
	}

	if len(motifs) == 0 {
		return  // no class above the threshold: honest silence
	}

	// The profile is the SET OF MOTIFS (form + observed position), not
	// a name. The conjecture's evidence is the MEAN of its members'
	// supports — the set is as strong as its average regularity,
	// computed ONCE here (recomputing at harvest would drift if more
	// samples arrive between Consolidate and the GetGenome snapshot).
	n.spec.Profile = strings.Join(motifs, "|")
	n.profileFilter = filterOnMotif(n.spec.Profile)

	n.consolidatedSupport = 0
	for _, s := range supports {
		n.consolidatedSupport += s
	}
	n.consolidatedSupport /= float64(len(supports))

	// Knowledge birth: the consolidation of a profile label is the
	// nucleus's only "learning" milestone. It is deliberately NOT
	// logged on the console anymore: each zone hosts SEVERAL cells,
	// each with its own nucleus perceiving the same filtered world —
	// every birth line would repeat near-identically once per cell.
	// The knowledge remains fully observable through the pool export
	// (profiles per zone, per generation) and the end-of-run audit of
	// emerging forms. Console silence, data honesty.
}

// Refine updates the specialization data of the nucleus IN PLACE,
// WITHOUT touching the accumulated learning (samples, motifFreq,
// consolidated profile). A refinement command (DifferentiationSignal
// from the morphological discovery) changes the FILTER, not the
// MEMORY: re-grafting a fresh nucleus on every refinement would reset
// the plastic learning at each generation and starve the consolidation
// thresholds forever — the tissue would observe endlessly and never
// know anything.
func (n *NucleusGrammatical) Refine(spec ZoneSpec) {
	// THE TWO VOCABULARIES ARE NOW TWO FIELDS (v1.3.1). The command
	// gloss (a category name from the host's morphological discovery)
	// goes to n.gloss and drives the filter; the CONSOLIDATED MOTIF
	// LABEL ("go@initial|ld@medial|en@final" — proposed by perception
	// itself) stays in spec.Profile and remains what the harvest
	// exports. The former single-field design let each refinement
	// gloss overwrite the learned form: the audit read the host's
	// category name where the tissue actually knew the motif.
	n.gloss = spec.Profile
	spec.Profile = n.spec.Profile  // the learned label is not negotiable

	n.spec = spec

	// The terminal alphabet may have changed with the new spec (BNF
	// evolution): invalidate the receptor cache — it will be rebuilt
	// from the fresh Terminals at the next observation.
	n.terminalSet = nil
	n.perceptive = false

	switch {
	case n.gloss != "":
		n.profileFilter = filterOnMotif(n.gloss)
	case n.spec.Profile != "":
		n.profileFilter = filterOnMotif(n.spec.Profile)
	default:
		n.profileFilter = filterOnTerminals(spec)
	}
}

// LearnedProfile: acquired knowledge — a profile and a conjecture.
func (n *NucleusGrammatical) LearnedProfile() (string, float64) {
	return n.spec.Profile, n.consolidatedSupport
}