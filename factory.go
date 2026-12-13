// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evocell

import (
	"math/rand"

	"github.com/vladopajic/go-actor/actor"
)

/* Exports */

func NewCell(codons []int, mbx actor.Mailbox[IMessage], mutationBoost float64, diffFactory DifferentiationFactory, seed int64, codonCeiling int) *Cell {
	return &Cell{
		metabolismMbx: mbx,
		codons: codons,
		mutationRate: 0.02,
		mutationBoost: mutationBoost,  // provided by the tissue from Cfg.MutationBoost
		diffFactory: diffFactory,
		codonCeiling: codonCeiling,  // point-mutation domain, from Cfg.CodonCeiling
		rng: rand.New(rand.NewSource(seed)),  // per-cell mutation stream
	}
}

// NewDifferentiationFactory returns the default nucleus factory: a
// grammatical nucleus built from the zone's spec. The tissue stays
// agnostic — the adapter may inject its own.
func NewDifferentiationFactory() DifferentiationFactory {
	return func(spec ZoneSpec) INucleus { return NewNucleusGrammatical(spec) }
}

// NewDifferentiationFactoryWithMaxSpan returns a nucleus factory with a
// host-injected observation ceiling (validation at variable n: -n 1,
// -n 2, -n 3 — the emergence must follow the world, never the compiled
// constant). span < 1 falls back to the compiled MaxMotifSpan.
func NewDifferentiationFactoryWithMaxSpan(span int) DifferentiationFactory {
	return func(spec ZoneSpec) INucleus { return NewNucleusGrammaticalWithSpan(spec, span) }
}

func NewImmune(seed int64) *ImmuneSystem {
	return &ImmuneSystem{
		failedPatterns: make(map[string]float64),
		rng: rand.New(rand.NewSource(seed)),
	}

}

func NewMembrane(self CellID, space *Space, immune *ImmuneSystem, seed int64, cellMbx actor.Mailbox[IMessage]) *Membrane {
	return &Membrane{
		metabolismMbx: actor.NewMailbox[IMessage](),
		cellMbx:       cellMbx,  // send-only: the CELL's inbox (relays land here)
		tissueMbx:     actor.NewMailbox[IMessage](),
		immune:        immune,
		space:         space,
		self:          self,
		rng:           rand.New(rand.NewSource(seed)),  // seed specific to the membrane
	}
}

// NewNucleusFor is the mandatory generic factory for any differentiation based on 
// specialization.
func NewNucleusFor(spec ZoneSpec) INucleus {
	// Route through the constructor: the learning maps must be
	// initialized (Observe/Consolidate write to them), and the span
	// ceiling must default to MaxMotifSpan — a struct literal would
	// leave a zero ceiling (no observation at all).
	n := NewNucleusGrammatical(spec)
	n.profileFilter = filterOnTerminals(spec)
	return n
}

// NewOrgan assembles the organ based on the BNF: the parent non-terminal 
// and  its child zones are derived from the grammar (GrammarZoning) — 
// never  invented. An organ without a BNF anchor is stillborn.
func NewOrgan(tissue *Tissue, parentNT string) *Organ {
	o := &Organ{
		nonTerminal: parentNT,
		tissue: tissue,
	}

	// Member zones: the non-terminals that are children of the parent, 
	// already registered by GrammarZoning (no duplication).
	for _, zone := range tissue.ZonesOf(parentNT) {
		o.zones = append(o.zones, zone)
	}

	return o
}

func NewTissue(cfg Config, genomes [][]int, diffFactory DifferentiationFactory) *Tissue {
	space := &Space{cfg: cfg}
	immune := NewImmune(cfg.Seed)
	t := &Tissue{cfg: cfg, 
		space: space, 
		immune: immune, 
		zoneOf: make(map[CellID]string),
		zonesOfParent: make(map[string][]string),  // filled in by GrammarZoning
	}
	actors := make([]actor.Actor, 0, 2*cfg.Cells)

	// Defensive guard: an empty seed population is a wiring bug (a hook
	// grafted onto an empty generation) — fail fast with a clear message
	// instead of a modulo-by-zero panic.
	if len(genomes) == 0 {
		panic("NewTissue: empty seed population — the hook was attached to a population of zero individuals")
	}

	for i := 0; i < cfg.Cells; i++ {

		// "met" = metabolismMbx: the private channel between the cell and
		// its membrane.
		met := actor.NewMailbox[IMessage]()

		mem := NewMembrane(CellID(i), space, immune, cfg.Seed+int64(i), met)

		// FREE CARDINALITY (cf. "flow, not identity"): the number of cells
		// is INDEPENDENT of the population size. The seed genome is a
		// starting point, not an identity: when Cells > len(genomes),
		// several cells start from the same genome and diverge through
		// their own dynamics (cycling modulo). The reverse (fewer cells
		// than genomes) simply ignores the surplus seeds.
		// The cell's rng stream is derived from the same Seed but
		// kept DISTINCT from its membrane's (membrane: Seed+i; cell:
		// Seed+i+Cells) — two roles, two draws, one reproducibility.
		cell := NewCell(genomes[i%len(genomes)], met, cfg.MutationBoost, diffFactory,
			cfg.Seed+int64(i)+int64(cfg.Cells), cfg.CodonCeiling)
		space.Register(mem.tissueMbx)
		t.metabolisms = append(t.metabolisms, met)

		// Each mailbox is an actor. ⚠ ONE MAILBOX PER CONSUMER: the
		// cell reads "met" alone; the membrane reads its own
		// metabolismMbx and its tissueMbx. No shared reader — a
		// go-actor mailbox delivers each message to ONE receiver only.
		actors = append(actors, met, mem.metabolismMbx, mem.tissueMbx, actor.New(mem), actor.New(cell))
		t.membraneMails = append(t.membraneMails, mem.metabolismMbx)
	}

	t.combined = actor.Combine(actors...).Build()
	return t
}