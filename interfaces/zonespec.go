// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package interfaces

// interfaces/zonespec.go — specialization as data.

// ZoneSpec describes a zone containing the information the tissue needs to 
// know — everything else is read from the evoGo grammar AT THE MOMENT of 
// differentiation. evocell contains NO grammar: the non-terminal is data, 
// not a type. If the BNF changes, the next generation re-zones based on the 
// new symbol table — the tissue follows the grammar, never the other way 
// around.
type ZoneSpec struct {

	// NonTerminal is the host area ANCHORED within the current BNF. It serves 
	// as the attachment point where a collected fragment can be integrated, 
	// in accordance with the derivation (evoGo.ProductionHistory).
	NonTerminal string

	// The terminals that this zone can produce serve as the raw material for 
	// filtering (CanAbsorb).
	Terminals []string

	// The potential sub-zones (BNF hierarchy) where the organs will assemble.
	Children []string

	// The contextual subcategory: a category name GLOSSED by the host's
	// discovery (evoGo's morphological vocabulary, cf. WeakestNT) —
	// never a category invented by the tissue. An empty profile
	// corresponds to the basic filtering of the non-terminal.
	Profile string

	// The zone's CODON DOMAIN within the host genome (v1.3.1): the
	// segment [Anchor, Anchor+Span). Derived by the adapter from the
	// zoning round-robin, it enforces the PARTIALITY principle: a
	// cell only ever integrates the segment of its own zone — a
	// full-genome rewrite belongs to the evolutionary loop's descent,
	// never to a cellular intervention. Span = 0: no domain (no
	// partial integration).
	Anchor int
	Span   int
}