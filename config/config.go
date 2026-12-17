// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package config

// config.go - Adjustment of the exploration-exploitation slider: the membrane 
// is porous at the beginning (high level of exchange) and impermeable by the 
// end.

// PorosityProfile manages the membrane's opening policy over successive 
// generations (early exploration, late exploitation).
type PorosityProfile struct {

	// Maximum exchange rate at the beginning of cycles (e.g., 0.9).
	StartPermeability float64

	// Minimum exchange rate at the end of cycles (e.g., 0.05).
	EndPermeability float64

	// Linear or sigmoid (the 'true' value for the final cycle corresponds 
	// to the "last generation").
	Annealing func(generation, maxGenerations int) float64
}

func LinearAnnealing(start, end float64) func(int, int) float64 {
	return func(gen, maxGen int) float64 {

		if maxGen <= 0 {
			return start
		}

		t := float64(gen) / float64(maxGen)
		return start + (end-start)*t
	}

}

type Config struct {
	
	// Number of cells in the tissue.
	Cells int  

	// Maximum fitness for a cell to die.
	DeathThreshold float64	

	// Minimum fitness required for a cell to divide.
	DivisionThreshold float64

	MaxGenerations int  // for porosity annealing

	// Mutation rate increase factor when a stress signal is received 
	// (collective response).
	MutationBoost float64

	// Membrane permeability profile.
	Porosity PorosityProfile

	// Signal propagation range (0 = entire tissue).
	QuorumRadius int

	// Seed for random number generators (immunity, membranes) —
	// injected to ensure reproducible and testable runs.
	Seed int64

	// Codon ceiling: the exclusive upper bound of the codon values
	// domain, [0, CodonCeiling). The HOST sets it (it mirrors the
	// genetic engine's codon alphabet — e.g. evoGo's CODONS_SIZE);
	// evocell stays agnostic. Zero or negative disables point
	// mutations (honest silence).
	CodonCeiling int

	// Motif span ceiling: the maximum n of the n-grams the plastic
	// nuclei observe (dynamic granularity observes every span from
	// 1 to this ceiling). The HOST sets it for validation runs at
	// variable granularity (-n 1, -n 2, -n 3); zero or negative
	// falls back to the compiled default (evocell.MaxMotifSpan).
	MaxMotifSpan int

	// Exposure sampling (roadmap level 1): number of world samples
	// drawn per generation. Zero or negative keeps the CONTINUOUS FULL
	// BATH (every sample re-diffused at every generation, cost
	// O(corpus × cells × generations) — fine for a small pilot corpus,
	// prohibitive at 1-5k words). A positive value delivers the world
	// in renewed per-generation draws, weighted by each sample's
	// Weight (frequency), without replacement within a generation:
	// exposure still accumulates across generations, at a contained
	// O(k × cells × generations) cost.
	ExposurePerGeneration int
}