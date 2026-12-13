// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package evogo

import (
	"github.com/svarin92/evoCell"
	"github.com/svarin92/evoCell/config"

	"github.com/svarin92/evoCell/renderer"

	"github.com/svarin92/evoGo/interfaces"
)

// Interfaces imported to ensure architectural consistency.
type (
	IDerivationResolver    = interfaces.IDerivationResolver
	IGenomeCarrier         = interfaces.IGenomeCarrier
	IHybridizationBinder   = interfaces.IHybridizationBinder
	IHybridizationHook     = interfaces.IHybridizationHook
	IMorphologicalPatterns = interfaces.IMorphologicalPatterns
	IIndividual            = interfaces.IIndividual
	IRuleModel             = interfaces.IRuleModel

	// v1.4.0: acquired immunity (host-side read of the tissue's
	// consolidated emerging profiles).
	IAcquiredProfileSource = interfaces.IAcquiredProfileSource
	AcquiredProfile        = interfaces.AcquiredProfile

	// v1.4.1: acquired immunity FEEDBACK (toxicity memory, evoCell
	// v0.2.0 step 3): the corrector reports every repair verdict per
	// (zone, motif); the hook routes it to the learning zone.
	IAcquiredImmunityReporter = interfaces.IAcquiredImmunityReporter

	// v1.4.7: cellular fragments — the host-side read of the zone's
	// knowledge split into healthy (exported) and toxic (revoked)
	// motifs, for the rendering (webui).
	ICellularFragmentSource = interfaces.ICellularFragmentSource
	ZoneFragments           = interfaces.ZoneFragments
)

// Alias ​​for concrete types.
type (
	Config                = config.Config

	DifferentiationSignal = evocell.DifferentiationSignal
	GeneFragment          = evocell.GeneFragment
	Tissue                = *evocell.Tissue

	Observer              = *renderer.Observer 
)