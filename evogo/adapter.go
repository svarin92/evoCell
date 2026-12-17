// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evogo

import (
	"math"
	"math/rand"
	"sort"

	evocell "github.com/svarin92/evoCell"
	"github.com/vladopajic/go-actor/actor"
)

// Hook adapts a Tissue to the HybridizationHook contract from evoGo.
// It also implements the optional wiring contract IHybridizationBinder
// (v1.3.0): evoGo injects the Genomizer's competences at attachment.
var _ IHybridizationHook = (*Hook)(nil)
var _ IHybridizationBinder = (*Hook)(nil)
var _ IAcquiredProfileSource = (*Hook)(nil)
var _ IAcquiredImmunityReporter = (*Hook)(nil)
var _ ICellularFragmentSource = (*Hook)(nil)
var _ IHybridizationHook = (*LazyHook)(nil)
var _ IAcquiredProfileSource = (*LazyHook)(nil)
var _ IAcquiredImmunityReporter = (*LazyHook)(nil)
var _ ICellularFragmentSource = (*LazyHook)(nil)

/* Hook */

type Hook struct {
	cfg    Config
	obs    Observer 
	tissue Tissue

	// --- Morphological discovery ---

	// The hook acts as a translator, converting evoGo patterns into 
	// differentiation commands.
	patterns IMorphologicalPatterns  // discovery engine (controller/morphology.go, v1.3.0)
	
	// The phenotypes of the latest generation are populated at each 
	// OnGenerationEnd, providing discovery elements to Discover, 
	// before being consumed by pushDifferentiation at the following 
	// OnGenerationStart.
	recentPhenotypes []string

	// Buffered world samples: filled by StreamWorld BEFORE the tissue is
	// seeded, flushed at the first OnGenerationStart (nil-safe streaming).
	pendingWorld []evocell.WorldSample

	// Dedicated rng stream for exposure sampling (level 1), derived
	// from cfg.Seed with a distinct offset so it never shares a stream
	// with immunity or membranes. Lazily initialized: only runs that
	// actually sample pay for it.
	worldRng *rand.Rand

	// The terminal and weakness resolver generalizes ITerminalResolver.
	resolver IDerivationResolver

	// zoneAnchor (v1.3.1): the codon domain of each zone in the host
	// genome — [Anchor, Anchor+Span), derived at seeding from the
	// zoning round-robin. PARTIALITY: every cellular intervention
	// (integrate, Deposit) is confined to the zone's own segment.
	zoneAnchor map[string]ZoneSegment
}

// ZoneSegment is a zone's codon domain: the half-open range
// [Anchor, Anchor+Span) within the host genome.
type ZoneSegment struct {
	Anchor int
	Span   int
}

// OnGenerationStart synchronizes the tissue with the GE population.
func (h *Hook) OnGenerationStart(gen int, pop []IIndividual) {

	if h.tissue == nil {

		// First generation: seed the tissue from the GE genomes.
		// The differentiation factory honors the host's span ceiling
		// (validation at variable n); absent or insane values fall
		// back to the compiled MaxMotifSpan.
		genomes := GenomesOf(pop)
		span := h.cfg.MaxMotifSpan
		if span < 1 {
			span = evocell.MaxMotifSpan
		}
		h.tissue = evocell.NewTissue(h.cfg, genomes, evocell.NewDifferentiationFactoryWithMaxSpan(span))
		h.tissue.Start()

		// Initial grammatical zoning: each cell is assigned to a zone
		// of the CURRENT BNF (round-robin — free cardinality: the flow,
		// not the identity). The adapter reads the symbol table,
		// translates it into ZoneSpec data, and the tissue
		// differentiates itself: it receives the grammar, never evoGo's
		// models. Sorted zone names: deterministic seeding.
		rules := h.resolver.SymbolTable()

		if len(rules) > 0 {
			zones := make([]string, 0, len(rules))

			for nt := range rules {
				zones = append(zones, nt)
			}

			sort.Strings(zones)

			// Codon domains (v1.3.1 — partiality principle): the host
			// genome is cut into len(zones) contiguous segments, one
			// per zone in the round-robin order. A cell ever integrates
			// ONLY its own segment — a full-genome rewrite belongs to
			// the evolutionary loop's descent.
			h.zoneAnchor = make(map[string]ZoneSegment, len(zones))
			genomeLen := 0

			if len(genomes) > 0 {
				genomeLen = len(genomes[0])
			}

			span := (genomeLen + len(zones) - 1) / len(zones)

			for i, nt := range zones {
				anchor := i * span

				if anchor+span > genomeLen {
					h.zoneAnchor[nt] = ZoneSegment{Anchor: anchor, Span: genomeLen - anchor}
				} else {
					h.zoneAnchor[nt] = ZoneSegment{Anchor: anchor, Span: span}
				}
			}

			for i := 0; i < h.cfg.Cells; i++ {
				nt := zones[i%len(zones)]
				seg := h.zoneAnchor[nt]
				h.tissue.AssignZone(evocell.CellID(i), nt)
				h.tissue.SendTo(evocell.CellID(i), DifferentiationSignal{
					Gen: gen,
					Spec: evocell.ZoneSpec{
						NonTerminal: nt,
						Terminals:   h.terminalsOf(nt),
						Children:    rules[nt],
						Anchor:      seg.Anchor,
						Span:        seg.Span,
					},
				})
			}

		}

		// Flush the buffered world samples through the SAME exposure
		// policy as every later generation (StreamWorld may be called
		// BEFORE the tissue exists — typically by main, right after
		// NewHook): the corpus diffuses like a morphogen gradient from
		// the very first tick. ⚠ v1.3.1: the buffer is KEPT (never
		// nilled) — the world is not a one-shot priming dose but a
		// CONTINUOUS bath: it is re-diffused at EVERY OnGenerationStart
		// (see diffuseWorld). A plastic nucleus consolidates only after
		// MinSamplesForProfile observations; a single pass through a
		// small corpus would starve the learning forever (the honest
		// silence of v1.3.0 runs was a famine, not a verdict).
		h.diffuseWorld()
		return
	}

	h.tissue.Tick(gen)

	// The world keeps bathing the tissue: the morphogen gradient is
	// PERMANENT, not a single dose. Each generation re-diffuses the
	// corpus, so the plastic nuclei accumulate exposure across
	// generations (12 words × 3 generations ≥ MinSamplesForProfile).
	h.diffuseWorld()

	// Consume the morphological discovery: the patterns filled at the
	// previous OnGenerationEnd become differentiation commands. The
	// hook translates; it never sees the fitnesses (Discover received
	// only high-performing phenotypes) nor the derivation (all
	// competences were delegated via the injected contracts).
	h.pushDifferentiation(gen)
}

// BindDerivationContext receives the evoGo Genomizer's competences at
// hook attachment time (Population.SetHybridizationHook →
// IHybridizationBinder). It implements evoGo's optional wiring
// contract: MANDATORY in spirit (both fields are the adapter's
// membrane, none is optional), but evoGo cannot force it on a hook
// it does not know — hence the type assertion. No fallback: an
// unbound hook panics visibly at the first terminalsOf call (an
// empty terminal set would silently filter everything: the worst
// failure mode for a learning system).
func (h *Hook) BindDerivationContext(resolver IDerivationResolver, patterns IMorphologicalPatterns) {
	h.resolver = resolver
	h.patterns = patterns
}

// AcquiredProfiles exports the tissue's consolidated knowledge to the
// host (IAcquiredProfileSource, v1.4.0): the learned emerging profiles,
// zone by zone, as the host's acquired-immunity source. This is the
// VALORIZATION endpoint of plasticity — the knowledge learned by the
// nuclei becomes a first-class data point consumed by the host's
// corrector (CorrectByAcquiredProfile), never a hidden setting.
//
// The host never translates the position classes ("initial", "medial",
// "final"): they are the shared protocol. Freshness is guaranteed by
// construction: LearnedProfiles reads snapshots reaped through the
// mailboxes, so the data is always actor-safe and as recent as the last
// harvest.
func (h *Hook) AcquiredProfiles() []AcquiredProfile {

	if h.tissue == nil {
		return nil // honest silence: no tissue, no knowledge
	}

	views := h.tissue.LearnedProfiles()

	// Deterministic order: map iteration would make the corrector's
	// candidate sequence nondeterministic across runs.
	names := make([]string, 0, len(views))

	for zone := range views {
		names = append(names, zone)
	}

	sort.Strings(names)

	out := make([]AcquiredProfile, 0, len(names))

	for _, zone := range names {

		v := views[zone]

		if v.Profile == "" {
			// v0.2.0 step 5: a zone whose every member is toxic (or
			// which only declares revocations) proposes nothing to
			// the corrector — the fragments channel carries the
			// toxicity, the acquired channel stays silent.
			continue
		}

		out = append(out, AcquiredProfile{
			NonTerminal: zone,
			Motifs:      v.Profile,
			Support:     v.Support,
		})
	}

	return out
}

// CellularFragments implements the optional ICellularFragmentSource
// contract (evoGo v1.4.7): the zone-by-zone split of the tissue's
// knowledge into HEALTHY motifs (the exported profile — the same data
// AcquiredProfile carries) and TOXIC motifs (the promises revoked by
// the toxicity memory). The host type-asserts this on the hook and
// renders both halves; a hook without a toxicity memory simply has
// an empty dark side. Actor-safe by construction: the data comes from
// the same snapshot harvest as AcquiredProfiles.
func (h *Hook) CellularFragments() []ZoneFragments {

	if h.tissue == nil {
		return nil // honest silence: no tissue, no knowledge
	}

	views := h.tissue.LearnedProfiles()

	// Deterministic order (cf. AcquiredProfiles).
	names := make([]string, 0, len(views))

	for zone := range views {
		names = append(names, zone)
	}

	sort.Strings(names)

	out := make([]ZoneFragments, 0, len(names))

	for _, zone := range names {
		v := views[zone]
		out = append(out, ZoneFragments{
			NonTerminal: zone,
			Healthy:     v.Profile,
			Support:     v.Support,
			Toxic:       v.Toxic,
		})
	}

	return out
}

// OnGenerationEnd harvests the best fragments PER ZONE and reinject them into
// the GE population via GenomeCarrier.Deposit — Symptom-based medicine: each
// weak individual receives fragments from THEIR area of weakness, not from
// all zones.
func (h *Hook) OnGenerationEnd(gen int, pop []IIndividual) {

	if h.tissue == nil {
		return  // the tissue has never been sown (hook nil-safe)
	}

	// 0. Elite echo (fitness bootstrap): the best individual of the
	// generation is broadcast as a fragment carrying a REAL fitness.
	// Without it, the tissue's donor fitnesses stay at 0.0 (a cell's
	// fitness only comes from integrated fragments) and every immune
	// comparison is degenerate. The echo crosses the NORMAL absorption
	// circuit — immune Screen, porosity, membrane relay — no shortcut.
	h.broadcastElite(pop)	

	// 1. HarvestByZone: the best fragments, grouped by non-terminal.
	perZone := h.tissue.HarvestByZone()  // map[nonTerminal][]GeneFragment
	                                     // keys = non-terminals from the BNF

	// 2. Deposit: graft onto weak individuals, targeted by zone.
	grafted := 0

	for _, w := range h.weakOn(pop) {
		fragments, ok := perZone[w.On]

		if !ok || len(fragments) == 0 {
			continue  // no therapy available for this non-terminal
		}

		if carrier := carrierOf(w.Ind); carrier != nil {
			seg := h.zoneAnchor[w.On]  // the weakness zone's codon domain

			codons, anchor := recombine(fragments, seg.Anchor, seg.Span)

			if anchor >= 0 {

				// Atomic deposit (evoGo contract v1.2.0): either the entire
				// tranche is added, or nothing changes.
				_ = carrier.Deposit(anchor, codons)
				grafted++
			}

		}

	}

	// 3. Traces: the Observer records the graft (pool.csv, tissue.dot).
	h.obs.RecordGenerationEnd(gen, grafted, perZone)

	// 4. Morphological matter: keep THIS generation's high-performing
	// phenotypes (fitness >= average — the mirror criterion of weakOn).
	// Discover never sees any fitness: the hook does the selection.
	// Filled here, consumed by pushDifferentiation at the next
	// OnGenerationStart.
	h.recentPhenotypes = performantPhenotypesOf(pop)
}

// broadcastElite broadcasts the generation's best individual (codons +
// fitness) as a gene fragment: the "elite echo". Its role is to BOOTSTRAP
// the tissue's donor fitness — a cell's fitness only comes from integrated
// fragments, so without an echo the first generations remain at 0.0 and
// avg_donor_fitness never leaves zero. The echo crosses the NORMAL
// absorption circuit: immune filtering (its fitness ≥ the tissue average
// lets it through), porosity, membrane relay — the hook never injects
// directly. From is a SENTINEL: the echo originates OUTSIDE the tissue
// (the hook), never from a cell; zone attribution during harvest always
// uses the EXCRETING cell's own identity.
func (h *Hook) broadcastElite(pop []IIndividual) {

	if len(pop) == 0 {
		return
	}

	best := pop[0]

	for _, ind := range pop[1:] {

		if ind.GetFitness() > best.GetFitness() {
			best = ind
		}

	}

	codons := CodonsOf(best)

	if len(codons) == 0 {
		return  // honest silence: nothing to echo
	}

	h.tissue.Broadcast(evocell.GeneFragmentMsg{
		GeneFragment: evocell.GeneFragment{
			From:    evocell.CellID(-1),  // sentinel: the outside world (the hook)
			Codons:  codons,
			Fitness: best.GetFitness(),
		},
	})
}

// performantPhenotypesOf returns the phenotypes of individuals whose
// fitness is at least the population's average — only these feed
// Discover: discovering shapes among the losers would be learning
// failure. Non-string phenotypes are skipped (honest silence, no
// coercion).
func performantPhenotypesOf(pop []IIndividual) []string {
	
	if len(pop) == 0 {
		return nil
	}
	
	avg := 0.0
	
	for _, ind := range pop {
		avg += ind.GetFitness()
	}
	
	avg /= float64(len(pop))
	out := make([]string, 0, len(pop))
	
	for _, ind := range pop {
	
		if ind.GetFitness() < avg {
			continue
		}
	
		if s, ok := ind.GetPhenotype().(string); ok {
			out = append(out, s)
		}
	
	}
	
	return out
}

// pushDifferentiation requires referring to the WeakestNT section — 
// it involves translating the discovered patterns into differentiation 
// commands.
func (h *Hook) pushDifferentiation(gen int) {

	for _, pattern := range h.patterns.Discover(h.recentPhenotypes, 0.3) {

		if pattern.Support < 0.3 {
			continue  // pattern too rare: no general re-grafting
		}

		// ZONAL ADDRESSING (v1.3.1): the command targets ONLY the cells
		// of the pattern's zone (SendToZone). The former BROADCAST
		// re-grafted every cell of a foreign zone at each discovery —
		// a plastic-memory reset in cascade, and the specialization
		// map scrambled to the last pattern. A refinement belongs to
		// its zone, as the zoning itself does (AssignZone + SendTo).
		h.tissue.SendToZone(pattern.NonTerminal, DifferentiationSignal{
			Gen: gen,  // traceability: the tick that issues the re-graft
			Spec: evocell.ZoneSpec{
				NonTerminal: pattern.NonTerminal,  // BNF ANCHOR (symbol table)
				Profile: pattern.Profile,  // refinement of the filtering

				// Codon domain: inherited from the zoning round-robin
				// (partiality — the re-graft preserves the zone's
				// segment; an unknown zone keeps Span 0).
				Anchor: h.zoneAnchor[pattern.NonTerminal].Anchor,
				Span:   h.zoneAnchor[pattern.NonTerminal].Span,

				// Terminals: read from the table for this non-terminal — this
				// constitutes the basis for filtering (filterOnTerminals).
				Terminals: h.terminalsOf(pattern.NonTerminal),
			},
		})
	}

}

// diffuseWorld bathes the tissue in the stored world corpus at every
// OnGenerationStart — the CONTINUOUS morphogen gradient. Exposure
// policy (roadmap level 1): with cfg.ExposurePerGeneration > 0 and a
// corpus larger than that budget, the world is delivered as a RENEWED
// PER-GENERATION DRAW instead of the full bath, containing the
// O(corpus × cells × generations) re-diffusion cost while exposure
// still accumulates across generations. Zero or negative keeps the
// historical full bath (correct for a small pilot corpus).
func (h *Hook) diffuseWorld() {
	if k := h.cfg.ExposurePerGeneration; k > 0 && len(h.pendingWorld) > k {
		for _, sample := range h.exposureSample(k) {
			h.tissue.Broadcast(evocell.WorldSampleMsg{WorldSample: sample})
		}
		return
	}
	for _, sample := range h.pendingWorld {
		h.tissue.Broadcast(evocell.WorldSampleMsg{WorldSample: sample})
	}
}

// exposureSample draws k distinct samples from the buffered world,
// each with probability proportional to its Weight (frequency):
// Efraimidis-Spirakis weighted reservoir — one pass, no mutation of
// the buffer. A non-positive weight counts as 1: frequency weights
// are positive by contract, but the sampler must never divide by
// zero on a degenerate world (honest degradation, never a panic).
func (h *Hook) exposureSample(k int) []evocell.WorldSample {
	if h.worldRng == nil {
		// Distinct offset from cfg.Seed: this stream must not share
		// its sequence with immunity or membrane randomness.
		h.worldRng = rand.New(rand.NewSource(h.cfg.Seed + 977))
	}
	type keyed struct {
		key float64
		idx int
	}
	keys := make([]keyed, 0, len(h.pendingWorld))
	for i, s := range h.pendingWorld {
		w := s.Weight
		if w <= 0 {
			w = 1
		}
		u := 1 - h.worldRng.Float64() // in (0, 1]: never Pow(0, x)
		keys = append(keys, keyed{key: math.Pow(u, 1/w), idx: i})
	}
	sort.Slice(keys, func(a, b int) bool { return keys[a].key < keys[b].key })
	out := make([]evocell.WorldSample, 0, k)
	for i := 0; i < k && i < len(keys); i++ {
		out = append(out, h.pendingWorld[keys[i].idx])
	}
	return out
}

// StreamWorld diffuses the world’s corpus into the fabric, drop by drop
// — the morphogen gradient. The corpus is loaded by the HOST (main.go or 
// evoGo): evocell reads no files; the world communicates solely through 
// messages. Each sample is weighted by its frequency within the corpus;
// plastic kernels deduce regularities via UNSUPERVISED heuristics (e.g.,
// recurring "-en" endings → the emergent motif "en@final", glossed by the
// HOST's discovery, never named by the tissue). The corpus constitutes
// the WORLD (vocabulary), never the GOAL (the evaluator’s target never 
// passes through this channel).
func (h *Hook) StreamWorld(corpus []string, freq map[string]float64) {

	// Nil-safe: before the tissue is seeded (first OnGenerationStart),
	// the samples are BUFFERED — main may legitimately stream the world
	// right after NewHook, before SearchLoop runs. v1.3.1: the buffer
	// is KEPT for the whole run — the world is a CONTINUOUS bath,
	// re-diffused at every generation (diffuseWorld), never a one-shot
	// priming dose. Samples streamed after seeding ALSO land in the
	// buffer and join the permanent bath.
	if h.tissue == nil {
	
		for _, word := range corpus {
			w := 1.0

			if f, ok := freq[word]; ok {
				w = f
			}

			h.pendingWorld = append(h.pendingWorld,
				evocell.WorldSample{Text: word, Weight: w})
		}
	
		return
	}

	ctx := actor.ContextStarted()

	for _, word := range corpus {
		w := 1.0

		if f, ok := freq[word]; ok {
			w = f
		}

		// The sample joins the PERMANENT bath (re-diffused at every
		// generation by diffuseWorld) and diffuses immediately.
		h.pendingWorld = append(h.pendingWorld,
			evocell.WorldSample{Text: word, Weight: w})

		h.tissue.Broadcast(evocell.WorldSampleMsg{
			WorldSample: evocell.WorldSample{Text: word, Weight: w},
		})
	}

	_ = ctx
}

// terminalsOf: the terminals of a non-terminal, read from the evoGo symbol 
// table (the builder reconstructs it for each BNF — the hook reads the 
// CURRENT table, never a static, fixed list).
func (h *Hook) terminalsOf(nonTerminal string) []string {
	return h.resolver.TerminalsOf(nonTerminal)
}

// ReportRepairOutcome implements the FEEDBACK contract of acquired
// immunity (evoGo v1.4.1, IAcquiredImmunityReporter): evoGo's corrector
// reports the verdict of every attempted repair, PER (zone, motif).
// The hook ROUTES the verdict to the zone that learned the motif —
// the toxicity memory belongs to the learner, and only the learner
// (v0.2.0 step 3): the nucleus keeps the per-motif failure streak,
// redeems on success, withdraws the motif from its export at the
// threshold, and remits by time. A verdict for a zone with no cell is
// an honest silence (SendToZone returns 0): nobody learned that motif,
// nobody scores it. No judgment, no interpretation, no fallback —
// the hook is a router, not a judge.
func (h *Hook) ReportRepairOutcome(zone, motif string, kept bool) {

	if h.tissue == nil {
		return // no tissue: nobody to tell, honest silence
	}

	h.tissue.SendToZone(zone, evocell.FailureReportMsg{Motif: motif, Kept: kept})
}

// weakestNonTerminalOf returns the weakest non-terminal from an
// individual's derivation. This is a PURE DELEGATION to the Genomizer 
// by contract: WeakestNT reads the ProductionHistory—data that only
// the controller possesses—and the hook simply REQUESTS it, mirroring 
// the behavior of terminalsOf. Individuals with no derivation history 
// (len == 0) return ("", false); from the Genomizer's perspective,
// these are not eligible for grafting.
func (h *Hook) weakestNonTerminalOf(ind IIndividual) (string, bool) {
	return h.resolver.WeakestNT(ind)
}

// weakOn returns the individuals with a fitness below the population's
// average, each labeled with its weakest non-terminal. Reading the 
// derivation history is delegated to the Genomizer's ProductionHistory 
// (evoGo contract): it is the component that knows which rule was derived 
// — not the adapter. It reads h.resolver (IDerivationResolver) to determine 
// the WeakestNT.
func (h *Hook) weakOn(population []IIndividual) []Weakness {
	avg := 0.0

	for _, ind := range population {
		avg += ind.GetFitness()
	}
	
	avg /= float64(len(population))
	weak := make([]Weakness, 0)
	
	for _, ind := range population {
	
		if ind.GetFitness() < avg {
	
			if nt, ok := h.weakestNonTerminalOf(ind); ok {
				weak = append(weak, Weakness{Ind: ind, On: nt})
			}
	
		}
	
	}
	
	return weak
}

/* LazyHook */

// LazyHook is a nil-safe decorator: it ignores calls until the activation 
// generation is reached ("rescue" mode — the mechanism kicks in when evoGo 
// stalls). 100% on the evocell side: evoGo remains unmodified; its contract 
// still consists of two methods.
type LazyHook struct {
	activateAt int
	inner      IHybridizationHook  // the real hook (tissue)
}

func (h *LazyHook) OnGenerationStart(gen int, pop []IIndividual) {

	if gen >= h.activateAt {
		h.inner.OnGenerationStart(gen, pop)
	}

}

func (h *LazyHook) OnGenerationEnd(gen int, pop []IIndividual) {

	if gen >= h.activateAt {
		h.inner.OnGenerationEnd(gen, pop)
	}

}

// AcquiredProfiles forwards the learned profiles THROUGH the decorator
// (v1.4.0 hardening): the host type-asserts the CONTRACT on whatever
// hook object it holds — a LazyHook that swallowed it would silently
// disable acquired immunity in "rescue" mode. Knowledge is knowledge
// whenever asked; only the GENERATION hooks are gated by activation.
func (h *LazyHook) AcquiredProfiles() []AcquiredProfile {

	if src, ok := h.inner.(IAcquiredProfileSource); ok {
		return src.AcquiredProfiles()
	}

	return nil
}

// ReportRepairOutcome forwards the repair verdicts THROUGH the decorator
// (v0.2.0 step 3): same hardening as AcquiredProfiles — the toxicity
// memory must not depend on the tissue being active. The verdicts of
// repairs attempted BEFORE activation are still honest feedback: the
// nuclei score them, their export simply has nothing consolidated yet.
func (h *LazyHook) ReportRepairOutcome(zone, motif string, kept bool) {

	if r, ok := h.inner.(IAcquiredImmunityReporter); ok {
		r.ReportRepairOutcome(zone, motif, kept)
	}
}

// CellularFragments forwards the zone fragments THROUGH the decorator
// (v1.4.7 hardening): same pattern as AcquiredProfiles — the rendering
// must not depend on the tissue's activation schedule. Knowledge is
// knowledge whenever asked.
func (h *LazyHook) CellularFragments() []ZoneFragments {

	if src, ok := h.inner.(ICellularFragmentSource); ok {
		return src.CellularFragments()
	}

	return nil
}

/* The transplant circuit (Harvest → Deposit) */

// A weak GE individual and the non-terminal on which its derivation 
// is limping — the “symptom” that the transplant must address.
type Weakness struct {
	Ind IIndividual
	On  string  // non-terminal host of the weakness zone
}