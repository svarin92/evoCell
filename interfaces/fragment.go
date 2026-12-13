// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package interfaces

// interfaces/fragment.go — the contract’s data model.

// CellID identifies a cell within the tissue (tracing, Space
// directory). Contract data: GeneFragment.From requires it, so it
// lives in the contracts package.
type CellID int

// GeneFragment is a piece of genetic DATA that passes through all 
// contracts (INucleus.CanAbsorb, ImmuneSystem.Screen, Harvest, hook 
// evoGo).
type GeneFragment struct {
	From    CellID   // transmitting cell
	Codons  []int    // genome fragment (codon sequence)
	Fitness float64  // transmitter fitness when sending

	// Perceptual channel: knowledge is consolidated by the originating cell 
	// at the end of the collection phase. Empty in the case of an excretion 
	// fragment (HGT) — only the COLLECTION snapshot carries the acquired 
	// knowledge (LearnedProfiles).
	Profile string   // emerging motifs of the zone (e.g., "go@initial|en@final")
	Support float64  // relative evidence of the profile (heuristic)

	// v0.2.0 step 5: the motifs REVOKED by the donor nucleus's toxicity
	// memory (withdrawn from Profile). Present only on collection
	// snapshots, like the profile itself. Nil: nothing revoked.
	Toxic []string // "seq@class" motifs at the toxicity threshold
}