// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evocell

import (
	"sort"   // ToxicMotifs: deterministic declaration order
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
	return NewNucleusGrammaticalWithSpan(spec, MaxMotifSpan)
}

// NewNucleusGrammaticalWithSpan builds a grammatical nucleus with an
// OBSERVATION CEILING of its own: the span parameter (n of the n-grams,
// 1..span) replaces the compiled default for validation runs at
// variable granularity (-n 1, -n 2, -n 3 — emergence must follow the
// world, never the constant). The floor is honest: a span below 1 falls
// back to MaxMotifSpan (absence of a sane value is not a zero ceiling).
func NewNucleusGrammaticalWithSpan(spec ZoneSpec, span int) *NucleusGrammatical {

	if span < 1 {
		span = MaxMotifSpan
	}

	return &NucleusGrammatical{
		spec:           spec,
		maxSpan:        span,
		motifFreq:      make(map[string]float64),
		motifSupports:  make(map[string]float64),
		failureStreak:  make(map[string]int),
		lastReportGen:  make(map[string]int),
	}
}

type NucleusGrammatical struct {
	spec ZoneSpec  // data from the current grammar

	// Observation ceiling of dynamic granularity: the nucleus
	// accumulates the n-grams of every span from 1 to maxSpan and
	// Consolidate elects the longest span that keeps its evidence
	// (cf. MaxMotifSpan, the compiled default). Host-injected for
	// validation at variable n; never written after construction.
	maxSpan int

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

	// motifSupports (v0.2.0 step 3): per-member relative support frozen at
	// consolidation — the export filter recomputes the profile's mean
	// evidence over the SURVIVING members when a toxic motif is withdrawn.
	motifSupports map[string]float64  // member motif → relative support

	// --- Toxicity memory (v0.2.0 step 3) ---
	//
	// The PERCEIVED knowledge (motifFreq) is never punished: the world's
	// regularity is true, it stays learned. What fails is the motif's
	// PROMISE OF REPAIR — and only that promise is revoked, at the EXPORT
	// (option A: withdrawn from the profile the corrector sees; zero
	// contract change). A motif redeems itself on the first KEPT repair
	// (the streak resets), and time alone redeems it too: no eternal
	// blacklist (cf. evoGo's FailedProduction for the same philosophy).
	failureStreak map[string]int  // motif → consecutive failed repair verdicts
	lastReportGen map[string]int  // motif → generation of its last verdict
	gen           int             // last generation announced by Tick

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
//
// v0.2.0 step 4 — TWO HONEST FILTERS, in order:
//
//  1. TOXIC LINEAGE: a fragment whose Profile carries a motif this
//     nucleus revoked (ToxicThreshold consecutive repair failures) is
//     refused — the knowledge it advertises is a promise this zone
//     learned to distrust. An HGT fragment (Profile empty) cannot be
//     refused on lineage: it carries no promise at all.
//
//  2. PERCEPTUAL ALIGNMENT (profileFilter): a collection fragment is
//     absorbed only if it shares at least one motif with the
//     consolidated profile (same knowledge lineage); HGT passes.
//
// Safe by construction: APPRENDRE (Observe, world bath) and ABSORBER
// (fragments, the zone's own genetic material) are two SEPARATE
// channels — this filter cannot starve learning, it protects the
// specialization of the receiver.
func (n *NucleusGrammatical) CanAbsorb(f GeneFragment) bool {

	if f.Profile != "" {

		for _, m := range strings.Split(f.Profile, "|") {
			if m != "" && n.isToxic(m) {
				return false  // toxic lineage: the advertised promise is revoked here
			}
		}
	}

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

	// Toxicity memory (v0.2.0 step 3): a motif whose repairs fail this
	// many times IN A ROW loses its export (the corrector stops seeing
	// it: zero candidate, zero wasted computation). Consecutive: a
	// single KEPT verdict redeems the whole streak.
	ToxicThreshold = 3

	// ToxicRemissionGens: a motif whose last verdict is older than this
	// many generations is redeemed by time alone — the world may have
	// changed (new profiles, new elites), the failed promise does not
	// bind forever. No eternal blacklist.
	ToxicRemissionGens = 3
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

	// DYNAMIC GRANULARITY (v0.2.0): the observation accumulates the
	// n-grams of EVERY span from 1 to MaxMotifSpan, at ALL their
	// positions: the position is part of the observation, not the
	// hypothesis — and so is the span, whose CHOICE is deferred to
	// consolidation (per class, per span: the decision phase owns
	// the discrimination, the observation stays neutral).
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
	// (totalWeight) carrying the motif — a longer motif is naturally
	// rarer, and consolidation accounts for that (longest span that
	// KEEPS its evidence, cf. Consolidate).
	for span := 1; span <= n.maxSpan; span++ {
		for _, m := range allNGrams(sample.Text, span) {
			if !n.expressible(m) {
				continue  // this motif is not of this zone's matter
			}
			n.motifFreq[m] += sample.Weight  // key « seq@position »
		}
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
		// DYNAMIC GRANULARITY (v0.2.0): spans 1..MaxMotifSpan live in
		// the same motifFreq, so the class elects the LONGEST span
		// whose dominant still exceeds MinProfileSupport. A long motif
		// ("ld@medial") wins only while it KEEPS its evidence; when
		// the corpus thins out, the class falls back to its shorter
		// shadow ("l@medial"), which needs strictly less exposure to
		// stay above the threshold. Granularity follows the world's
		// actual regularity, never a fixed n=2.
		motif, freq := "", 0.0
		for span := n.maxSpan; span >= 1; span-- {
			candidate, f := argMaxInClass(n.motifFreq, class, span)
			if candidate != "" && f/n.totalWeight >= MinProfileSupport {
				motif, freq = candidate, f
				break  // first (longest) dominant with evidence wins
			}
		}

		if motif == "" {
			continue  // no span of this class kept its regularity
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
	// v0.2.0 step 3: each member's support is FROZEN here as well, so
	// the export filter (LearnedProfile) can recompute the mean over
	// the SURVIVING members when a toxic motif is withdrawn — without
	// the frozen per-member evidence ever drifting.
	n.motifSupports = make(map[string]float64, len(motifs))

	for i, m := range motifs {
		n.motifSupports[m] = supports[i]
	}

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

		// v0.2.0 step 4: the gloss is a CATEGORY NAME ("suffix", "root" —
		// the host's discovery vocabulary), never a "seq@class" motif:
		// motif alignment on a name would be a LIE. The command
		// vocabulary refines the zone's ALPHABET, so the honest filter
		// for a glossed nucleus is the terminals of the refined spec.
		n.profileFilter = filterOnTerminals(spec)
	case n.spec.Profile != "":
		n.profileFilter = filterOnMotif(n.spec.Profile)
	default:
		n.profileFilter = filterOnTerminals(spec)
	}
}

// LearnedProfile: acquired knowledge — a profile and a conjecture.
//
// v0.2.0 step 3 — EXPORT FILTER (option A): a motif at the toxicity
// threshold is WITHDRAWN from the EXPORTED profile (the corrector sees
// it no more: zero candidate, zero wasted computation, zero contract
// change — the AcquiredProfile v1.4.0 contract stays intact). The
// PERCEIVED knowledge (motifFreq, spec.Profile) is untouched: the
// world's regularity is true, only its promise of repair is revoked.
// The exported evidence is the mean over the SURVIVING members; all
// members toxic → honest silence ("" profile: the zone disappears from
// the export until redemption or remission).
func (n *NucleusGrammatical) LearnedProfile() (string, float64) {

	members := strings.Split(n.spec.Profile, "|")

	kept := make([]string, 0, len(members))
	support := 0.0

	for _, m := range members {

		if n.isToxic(m) {
			continue  // revoked promise: withdrawn from the export
		}

		kept = append(kept, m)
		support += n.motifSupports[m]
	}

	if len(kept) == 0 {
		return "", 0  // every member toxic: honest silence at the export
	}

	return strings.Join(kept, "|"), support / float64(len(kept))
}

// RegisterFailure scores the verdict of an attempted acquired repair
// (relayed by the membrane, cf. FailureReportMsg). kept=true: the
// repair strictly improved fitness — the motif is REDEEMED, its whole
// failure streak resets (success begets export). kept=false: the
// candidate was restored — one more broken promise for the motif.
// The PERCEPTION is never punished: motifFreq is untouched.
func (n *NucleusGrammatical) RegisterFailure(motif string, kept bool) {

	if kept {
		delete(n.failureStreak, motif)  // redemption: the streak resets
		n.lastReportGen[motif] = n.gen
		return
	}

	n.failureStreak[motif]++
	n.lastReportGen[motif] = n.gen
}

// OnGeneration receives the tissue's clock (relayed by the cell on
// Tick): it keeps the toxicity memory in GENERATIONS and applies the
// REMISSION — a motif whose last verdict ages beyond
// ToxicRemissionGens is redeemed by time alone, whatever its streak.
// The world may have changed; no blacklist is eternal.
func (n *NucleusGrammatical) OnGeneration(gen int) {

	n.gen = gen

	for motif, last := range n.lastReportGen {

		if gen-last >= ToxicRemissionGens && n.failureStreak[motif] > 0 {
			delete(n.failureStreak, motif)  // remission: time redeems
		}
	}
}

// isToxic reports whether the motif's repair promise is revoked: its
// CONSECUTIVE failures reached the threshold. The perception stays
// intact — only the export (and later, the fragment absorption of
// step 4) is affected.
func (n *NucleusGrammatical) isToxic(motif string) bool {
	return n.failureStreak[motif] >= ToxicThreshold
}

// ToxicMotifs implements the optional IToxicNucleus contract: the
// motifs currently withdrawn from the export, in deterministic order.
// The withdrawal is an ABSENCE in LearnedProfile; this makes it a
// presence for the host's rendering (the toxicity memory is knowledge
// too). Called from the cell's actor context only (snapshot path).
func (n *NucleusGrammatical) ToxicMotifs() []string {

	out := make([]string, 0, len(n.failureStreak))

	for motif, streak := range n.failureStreak {

		if streak >= ToxicThreshold {
			out = append(out, motif)
		}
	}

	sort.Strings(out) // deterministic: same memory, same declaration

	return out
}
