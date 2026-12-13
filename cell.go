// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evocell

// cell.go - the cell actor.

import (
	"math/rand"

	"github.com/vladopajic/go-actor/actor"
)

// Cell is the cellular agent: it carries a genome (codons), a fitness value,
// and a mutation rate modulated by received signals.
type Cell struct {
	metabolismMbx actor.Mailbox[IMessage]  // the CELL's inbox (relayed to by its membrane)
	codons        []int
	fitness       float64
	mutationRate  float64
	mutationBoost float64  // stress response — received from the tissue when constructing

	// Point-mutation domain: [0, codonCeiling) — the codon alphabet,
	// configured by the host (Config.CodonCeiling). Non-positive
	// disables the draw (honest silence).
	codonCeiling int

	// rng: the cell's OWN mutation draw (distinct stream per cell,
	// derived from Config.Seed — reproducible runs, no shared races).
	rng *rand.Rand

	// diffFactory: injected at the initial seeding stage — it serves
	// as the conduit for any re-grafting of the core (plasticity; cf.
	// DifferentiationSignal). Nil indicates a fixed specialization
	// (v0.1.0, without an injected factory).
	diffFactory   DifferentiationFactory

	// the nucleus is nil for a pure (totipotent) stem cell; once grafted, 
	// it specializes the metabolism (VowelCell, ConsonantCell...).
	nucleus      INucleus

	// profile is the current contextual sub-filtering (a gloss posed by
	// the HOST's discovery — never a category invented by the tissue),
	// updated by DifferentiationSignal — a refinement, not a new area.
	profile      string
	stressed     bool
}

// baselineMutationRate determines the resting metabolic rate. The 
// tick returns the cell to a calm state before mutation: stress is 
// a transient excitation, not a permanent state.
func (c *Cell) baselineMutationRate() float64 { return 0.02 }

// Within DoWork, the nucleus modulates behaviors:
// - mutate(): the domain's mutation rate (n.mutateRate)
// - AbsorbVerdict: dual filtering based on immunity and specialization
//   (if c.nucleus != nil && !c.nucleus.CanAbsorb(fragment) → rejection)
// - Tick: Express(codons) for excretion — a VowelCell only excretes
//   fragments useful for vowels (targeted horizontal transfer).
func (c *Cell) DoWork(ctx actor.Context) actor.WorkerStatus {

	select {
	case <-ctx.Done():
		return actor.WorkerEnd
	case msg := <-c.metabolismMbx.ReceiveC():

		switch v := msg.(type) {
		case Tick:
			c.mutationRate = c.baselineMutationRate()  // return to calm
			c.mutate()

			// Generation clock (v0.2.0 step 3): the plastic nucleus keeps
			// its toxicity memory in GENERATIONS — a motif whose last
			// verdict ages beyond the remission period is redeemed by
			// time alone (no eternal blacklist). The cell passes the
			// clock, never the intention.
			if n, ok := c.nucleus.(interface{ OnGeneration(gen int) }); ok {
				n.OnGeneration(v.Generation)
			}

		case AbsorbVerdict:

			// Fragment validated by the immunity: transgenesis.
			// A segment of its genome is replaced by the fragment.
			//
			// v0.2.0 step 4 — DUAL FILTERING (the v0.1.0 comment above
			// finally made true): the membrane's immune verdict is
			// NECESSARY, not sufficient. The nucleus's specialization
			// has the final word on its own zone's matter — perceptual
			// alignment (a collection fragment shares the receiving
			// zone's knowledge lineage) and toxic lineage (no motif of
			// the fragment's profile is revoked here). A refusal here is
			// a specialization event, not an immune one: the membrane
			// already spoke; the nucleus speaks for its zone. A
			// totipotent cell (nucleus nil) keeps integrating — no
			// zone, no specialization to protect.
			if v.Verdict.Accepted && (c.nucleus == nil || c.nucleus.CanAbsorb(v.Fragment)) {
				c.integrate(v.Fragment)
			}

		case BroadcastSignal:
	
			// Quorum sensing: the chemical signal modulates behavior.
			switch v.Signal.Kind {
			case SignalStress:

				// A neighbor is suffering → increase her mutation to seek
				// a solution FOR THE COLONY (collective intelligence).
				c.mutationRate *= c.mutationBoost

			case SignalStability:

				// A neighbor is solid → calm down, stabilize the area.
				c.mutationRate *= 0.5
			}			

		case GetGenome:

			// Response to a harvest request: defensive copy; the ecosystem 
			// never sees the live genome. The snapshot ALSO captures the 
			// consolidated knowledge of the plastic core (profile + evidence) 
			// — it is through this collection process that plasticity becomes 
			// exportable knowledge (LearnedProfiles), without ever reading a 
			// living core from the outside.
			snap := GenomeSnapshot{
				Codons: append([]int(nil), c.codons...),
				Fitness: c.fitness,
				Nucleus: c.nucleusDesc(),
			}


			if pn, ok := c.nucleus.(IPlasticNucleus); ok {
				snap.Profile, snap.Support = pn.LearnedProfile()
			}

			// v0.2.0 step 5: the revoked promises travel with the
			// same snapshot — the toxicity memory is knowledge too
			// (optional contract: a nucleus without it declares
			// nothing, the snapshot stays silent).
			if tn, ok := c.nucleus.(IToxicNucleus); ok {
				snap.Toxic = tn.ToxicMotifs()
			}

			v.Reply.Send(ctx, snap)

		case DifferentiationSignal:

			// The membrane relays a differentiation command: the cell 
			// re-grafts its nucleus from the factory, configured
			// according to its specialization (based on data from the 
			// current BNF). It obeys without knowing the intention 
			// expressed by evoGo.
			if c.diffFactory != nil {

				// REFINEMENT vs RE-GRAFT (v1.3.1). A command concerning
				// the CURRENT zone is a REFINEMENT: the nucleus is
				// updated IN PLACE (Refine), its plastic memory (samples,
				// motifFreq) preserved. Re-grafting a fresh nucleus on
				// every refinement would reset the learning at each
				// generation and starve the consolidation thresholds
				// forever. A command for a DIFFERENT zone is a true
				// re-graft: the cell changes specialty — and legitimately
				// starts a new perception history (new domain, new
				// observations).
				if cur := c.nucleus; cur != nil && cur.Zone().NonTerminal == v.Spec.NonTerminal {
				
					if r, ok := cur.(interface{ Refine(ZoneSpec) }); ok {
						r.Refine(v.Spec)
					} else {
						c.GraftNucleus(c.diffFactory(v.Spec))
					}
				
				} else {
					c.GraftNucleus(c.diffFactory(v.Spec))
				}

				c.profile = v.Spec.Profile  // refinement of the filtering
			}
			
		case WorldSampleMsg:

			// The membrane has perceived a sample of the world: the plastic 
			// core (if grafted) ingests the statistics and refines the
			// profile of its own zone. The cell does not understand the world
			// — it leaves it to its own interpretation.
			if pn, ok := c.nucleus.(IPlasticNucleus); ok {

				// Phase 1.
				pn.Observe(v.WorldSample)

				// Phase 2 immediately follows phase 1: the cell makes a 
				// proposal as soon as the thresholds are crossed — the 
				// observer conjectures, never the supervisor.
				pn.Consolidate()
			}

		case FailureReportMsg:

			// TOXICITY FEEDBACK (v0.2.0 step 3): the verdict of an acquired
			// repair attempt, relayed by the membrane. The cell does not
			// score its own knowledge — it hands the report to the plastic
			// nucleus, which keeps the per-motif failure streak (redemption
			// on success, toxicity at the threshold, remission by time).
			// The optional-interface assertion keeps the contract LOCAL:
			// a nucleus without the method simply receives no feedback.
			if n, ok := c.nucleus.(interface {
				RegisterFailure(motif string, kept bool)
			}); ok {
				n.RegisterFailure(v.Motif, v.Kept)
			}

		}

		return actor.WorkerContinue
	}

}

// GraftNucleus grafts a specialized nucleus (differentiation of the 
// VowelCell, VerbCell, etc.) — mirror of the evoGo IOrganism mechanism.
func (c *Cell) GraftNucleus(n INucleus) { c.nucleus = n }

// integrate is transgenesis — the fragment validated by immunity
// modifies PART of the genome: only the CODON DOMAIN of the cell's own
// zone ([Anchor, Anchor+Span) in the ZoneSpec), never the whole genome
// (partiality principle: a full rewrite belongs to the evolutionary
// loop's descent, never to a cellular intervention). Defensive copy:
// the received fragment belongs to the message; it is never shared.
func (c *Cell) integrate(frag GeneFragment) {

	if c.nucleus == nil {
		return  // totipotent cell: no zone, no codon domain, nothing to graft
	}

	spec := c.nucleus.Zone()

	if spec.Span <= 0 || len(frag.Codons) == 0 {
		return  // no domain configured, or nothing to graft: honest silence
	}

	end := spec.Anchor + spec.Span

	if spec.Anchor < 0 || end > len(frag.Codons) || end > len(c.codons) {
		return  // domain outside the donor or the host: honest silence
	}

	copy(c.codons[spec.Anchor:end], frag.Codons[spec.Anchor:end])
	c.fitness = frag.Fitness  // donor fitness, until the next evaluation
}

// mutate performs POINT mutations on the genome, at the current rate
// (baseline 0.02, boosted by stress signals — cf. BroadcastSignal).
//
// PRINCIPLE (mirror of evoGo): any cellular intervention is PARTIAL.
// Mutation touches isolated codons, never the whole genome — a full
// rewrite belongs to the evolutionary loop's descent (the parents'
// offspring), never to a cell. If a nucleus is grafted, it may first
// express its metabolic specialization on the codons.
func (c *Cell) mutate() {

	if c.nucleus != nil {
		c.codons = c.nucleus.Express(c.codons)  // metabolic specialization
	}

	if c.codonCeiling <= 0 {
		return  // no codon alphabet configured: honest silence
	}

	// Each codon mutates independently, with probability c.mutationRate.
	// The draw uses the cell's OWN rng (a distinct stream per cell,
	// derived from Config.Seed: reproducible runs, no shared-state
	// race between cells).
	for i := range c.codons {

		if c.rng.Float64() < c.mutationRate {
			c.codons[i] = c.rng.Intn(c.codonCeiling)
		}

	}
}

// nucleusDesc describes the plugin (zone + profile) for rendering (DOT 
// color), without exposing the nucleus itself.
func (c *Cell) nucleusDesc() string {

	if c.nucleus == nil {
		return "totipotent"
	}

	spec := c.nucleus.Zone()

	if spec.Profile != "" {
		return spec.NonTerminal + "/" + spec.Profile
	}

	return spec.NonTerminal
}