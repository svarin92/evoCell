// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evocell

// membrane.go - the central actor.

import (
	"math/rand"

	"github.com/vladopajic/go-actor/actor"
)

// Membrane is an actor: the cell's sole entry and exit point. It has TWO
// mailboxes of its own, plus a send-only reference to the CELL's inbox.
//
// ⚠ One mailbox per consumer (go-actor semantics): a mailbox delivers
// each message to exactly ONE receiver. Sharing a mailbox between the
// membrane and the cell would make them silently steal each other's
// messages — and relaying into one's OWN inbox makes the membrane swallow
// what it meant to forward (the bug that froze the tissue's dynamics).
type Membrane struct {

	// metabolismMbx: the membrane's OWN inbox (its side of the
	// metabolism channel) — Tick (porosity) and future ExcreteRequest.
	metabolismMbx actor.Mailbox[IMessage]

	// cellMbx: the CELL's inbox — send-only from the membrane. Every
	// relay (verdicts, differentiation, world samples, signals) lands
	// HERE: the cell never hears the outside world directly.
	cellMbx actor.Mailbox[IMessage]

	// Ecosystem: channel with neighboring membranes (via Space).
	tissueMbx     actor.Mailbox[IMessage]
	immune        *ImmuneSystem
	permeability  float64  // updated on every tick
	space         *Space   // neighbor directory (CellID → MailboxSender)
	self          CellID

	// Random membrane decisions (whether or not to excrete a fragment,
	// with a probability equal to the current porosity).
	rng           *rand.Rand  // Random Number Generator
}

// DoWork is the membrane actor's loop.
func (m *Membrane) DoWork(ctx actor.Context) actor.WorkerStatus {

	select {
	case <-ctx.Done():
		return actor.WorkerEnd
	
	case msg := <-m.metabolismMbx.ReceiveC():
		m.handleMetabolism(ctx, msg)
		return actor.WorkerContinue
	
	case msg := <-m.tissueMbx.ReceiveC():
		m.handleTissue(ctx, msg)
		return actor.WorkerContinue
	}

}

// handleMetabolism processes requests for its cell.
func (m *Membrane) handleMetabolism(ctx actor.Context, msg IMessage) {

	switch v := msg.(type) {
	case ExcreteRequest:

		// --- EXCRETION — Horizontal Gene Transfer (HGT) ---
		// Send if the probability corresponds to the current porosity: 
		// porous at the start of the cycle (exploration), impermeable 
		// at the end (exploitation).
		if m.rng.Float64() <= m.permeability {
			m.space.Excrete(ctx, v.Fragment)
		}

	case Tick:

		// The tissue clock updates the porosity (annealing).
		m.permeability = m.space.PorosityAt(v.Generation)

	}

}

// handleTissue processes what comes from the outside.
func (m *Membrane) handleTissue(ctx actor.Context, msg IMessage) {

	switch v := msg.(type) {
	case GeneFragmentMsg:

		// --- ABSORPTION —--
		// Nothing is integrated directly: immune filtering first, verdict 
		// afterwards. (The v.GeneFragment data is unfolded from the envelope 
		// for analysis; immunity and the nucleus pass judgment on a piece of 
		// DATA.)
		frag := v.GeneFragment
		verdict := m.immune.Screen(frag, m.space.AverageFitness(), m.permeability)
	
		if verdict.Accepted {

			// Transfer validated → relayed to the cell via metabolism.
			// The FRAGMENT travels WITH the verdict: the membrane is a
			// gateway, not a paper shredder — dropping the matter here
			// would leave integrate() with empty codons forever (the
			// zero-value AbsorbVerdict bug: verdict without fragment).
			m.cellMbx.Send(ctx, AbsorbVerdict{
				Fragment: frag,
				Verdict:  verdict,
			})

		}

	case ChemicalSignal:

		// --- SIGNALING — quorum sensing--- 
		// The signal crosses the membrane and influences the cell's behavior.
		m.cellMbx.Send(ctx, BroadcastSignal{Signal: v})
	

	case PorosityUpdate:
		
		// TICK — the annealed porosity of the current generation.
		m.permeability = v.Permeability

	case DifferentiationSignal:

		// PLASTICITY — a command for re-grafting originating from the 
		// outside world (via the Space). The membrane RELAYS this to its 
		// cell: it is the sole gateway to the outside world, converting 
		// context into specialization — the cell itself never hears the 
		// rationale.
		m.cellMbx.Send(ctx, v)

	case WorldSampleMsg:

		// PERCEPTION — a sample of the world (a corpus delivered by the
		// hook, drop by drop). The membrane is the cell’s sensory organ: 
		// it perceives, it relays — the nucleus will learn what these 
		// morphological statistics signify for ITS own zone.
		m.cellMbx.Send(ctx, v)

	case FailureReportMsg:

		// TOXICITY FEEDBACK (v0.2.0 step 3) — the verdict of an attempted
		// acquired repair, delivered by the hook. The membrane is not a
		// judge of its cell's knowledge: it relays the report, the
		// nucleus keeps the score. Same gateway rule as perception —
		// the outside world never speaks to the nucleus directly.
		m.cellMbx.Send(ctx, v)

	}

}