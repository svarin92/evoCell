// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evocell

// space.go - the tissue and the diffusion.

import (
	"github.com/vladopajic/go-actor/actor"
)

// Space is the tissue: registry of membranes (CellID → MailboxSender),
// collective statistics, and signal broadcasting engine (quorum sensing).
type Space struct {
	membranes []actor.Mailbox[IMessage]  // "ecosystem" mailboxes of each membrane
	cfg Config
	avg float64  // average tissue fitness (updated each generation)
}

// AverageFitness exposes the average fitness of the tissue (used by the
// immune system). Reflects the LAST completed harvest — the immune
// Screen compares incoming donors against the tissue's current level,
// not against zero.
func (s *Space) AverageFitness() float64 { return s.avg }

// SetAverage updates the tissue's reference fitness. Called by the Tissue
// at each harvest: the average of the collected snapshots becomes the
// selection threshold of the next immune screenings. The first generation
// screens against zero (avg = 0 by default): everything at least neutral
// passes — the honest bootstrap.
func (s *Space) SetAverage(avg float64) { s.avg = avg }

// Broadcast disseminates a generic message to all membranes (relaying signals 
// from the outside world: DifferentiationSignal; cf. plasticity).
func (s *Space) Broadcast(ctx actor.Context, msg IMessage) {

	for _, mbx := range s.membranes {
		_ = mbx.Send(ctx, msg)
	}

}

// BroadcastSignal broadcasts a chemical signal within the quorum radius.
func (s *Space) BroadcastSignal(ctx actor.Context, sig ChemicalSignal) {

	for _, mbx := range s.membranes {
		mbx.Send(ctx, sig)
	}

}

// Excrete releases a fragment to a neighboring cell (or cells).
func (s *Space) Excrete(ctx actor.Context, f GeneFragment) {

	// Here, the fragment is simply broadcast to everyone. However, a more
	// refined approach based on topology (Moore grid, etc.) is possible.
	for _, mbx := range s.membranes {
		mbx.Send(ctx, GeneFragmentMsg{GeneFragment: f})  // sealed envelope
	}

}

// PorosityAt calculates the permeability for the current generation.
func (s *Space) PorosityAt(gen int) float64 {
	return s.cfg.Porosity.Annealing(gen, s.cfg.MaxGenerations)
}

func (s *Space) Register(mbx actor.Mailbox[IMessage]) {
	s.membranes = append(s.membranes, mbx)
}

// SendTo addresses ONE cell's membrane through the registry: the
// membranes are registered in cell order (CellID i → membranes[i]),
// which is what makes TARGETED zoning possible — an initial
// DifferentiationSignal must reach one cell, not all of them
// (a broadcast would re-graft every nucleus with the same zone).
func (s *Space) SendTo(id CellID, msg IMessage) bool {
	if int(id) < 0 || int(id) >= len(s.membranes) {
		return false // unknown cell: honest silence, no panic
	}
	return s.membranes[id].Send(actor.ContextStarted(), msg) == nil
}

// SetPorosity updates the porosity of all the tissue's membranes (called 
// by Tick: a single value, annealed according to the annealing profile).
func (s *Space) SetPorosity(p float64) {
	ctx := actor.ContextStarted()  // off-actor send (Tick relay)

	for _, mbx := range s.membranes {
		_ = mbx.Send(ctx, PorosityUpdate{Permeability: p})
	}

}
