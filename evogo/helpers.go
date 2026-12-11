// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evogo

import evocell "github.com/svarin92/evoCell"

// evogo/helpers.go — translation between the two worlds.

// carrierOf returns an individual's GenomeCarrier — the evoGo contract
// (v1.2.0) by which a host genome accepts a codon deposit. Nil if the
// individual does not expose the contract: the graft is simply ignored
// (carrier OPTIONAL, see contract semantics).
func carrierOf(ind IIndividual) IGenomeCarrier {
	carrier, _ := ind.(IGenomeCarrier)
	return carrier
}

// CodonsOf extracts the slice of codons from an evoGo individual. The
// concrete type of IIndividual determines the access method; the adapter
// makes no assumptions about the internal structure of the genome.
func CodonsOf(ind IIndividual) []int {

	// Implementation committed to integration: based on the actual
	// IIndividual interface (e.g., ind.GetGenome()), including
	// defensive copying — the tissue must never mutate the host genome.
	return append([]int(nil), ind.GetGenome()...)
}

// GenomesOf extracts the genomes (codon segments) from a population of evoGo 
// individuals. It is used to seed the tissue (OnGenerationStart, gen 0): each 
// complete genome will be broken down into fragments by the zones.
func GenomesOf(pop []IIndividual) [][]int {
	out := make([][]int, 0, len(pop))

	for _, ind := range pop {
		out = append(out, CodonsOf(ind))
	}

	return out
}

// recombine resolves the graft for a weak individual: the zone's own
// codon domain ([anchor, anchor+span), from the zoning round-robin) of
// the best fragment is grafted at the SAME position in the host genome.
// PARTIALITY (principle): only the zone's segment crosses — the rest
// of the host genome and of the donor genome never mix.
func recombine(fragments []GeneFragment, anchor, span int) (codons []int, at int) {
	best := evocell.BestFragmentOf(fragments)

	if anchor < 0 || span <= 0 {
		return nil, -1  // no codon domain: honest silence, nothing changes
	}

	end := anchor + span

	if end > len(best.Codons) {
		return nil, -1  // donor shorter than the domain: nothing graftable
	}

	// Only the zone's segment — defensive copy: the fragment belongs
	// to the harvest, the deposit takes ownership of its own tranche.
	return append([]int(nil), best.Codons[anchor:end]...), anchor
}