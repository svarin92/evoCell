// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package renderer

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/vladopajic/go-actor/actor"
)

// Observer is an actor that receives COPIES of the tissue's messages
// (via the coordinator) and maintains the cellular system's visual state.
// Spy/Observer pattern: non-intrusive rendering, zero impact on the metabolism.
//
// TEST BENCH IMPLEMENTATION (v1.3.x): the cell-level wiring (mailbox
// branching by the coordinator, cf. roadmap D1) is not in place yet, so
// the visual state is fed by the PUBLIC hinge — RecordGenerationEnd,
// called by the hook at every generation with the harvested fragments
// per zone. It already yields the two exports that measure what the
// tissue BRINGS: pool.csv (the gene pool enrichment curve) and
// tissue.dot (the zone map with fragments and emerging profiles).
type Observer struct {
	Mbx actor.Mailbox[IMessage] // subscription mailbox (branched by the coordinator)

	// Visual state aggregated by record() — never read by the metabolism.
	Zones  map[string]*ZoneView  // Z: cells per zone, grafted Nucleus
	HGT    []TransferView        // M: excretions (origin, target, generation)
	Immune []VerdictView         // I: self/non-self verdicts + learned motifs
	Quorum map[string][]TickView // stress/stability signals per zone and tick
	Pool   []PoolRow             // T: pool diversity/quality per generation

	// Zone-level aggregation of the LATEST generation's harvest —
	// the material of tissue.dot at test-bench granularity.
	lastZones map[string]zoneStat
}

// zoneStat: a zone's harvest aggregates (unexported: test-bench view).
type zoneStat struct {
	fragments int
	diversity int    // distinct codon sequences
	avgDonor  float64 // average fitness of the donor cells
	profile   string  // most supported emerging profile ("" if none)
	support   float64 // its support
}

// --- View types: the visual state aggregated by record() ---
// Each view is a flat, immutable projection of a tissue message:
// the Observer never keeps a reference to a live object.

// ZoneView (Z): a grammatical zone and its cells.
type ZoneView struct {
	Name    string            // host non-terminal (e.g. "vowel")
	Cells   []CellID          // cells present
	Nuclei  map[CellID]string // grafted Nucleus (DOT node color)
}

// TransferView (M): an HGT transfer, for the graph's edges.
type TransferView struct {
	From, To CellID
	Gen, Tick int
	Codons int // fragment size (thickness ∝ porosity)
}

// VerdictView (I): an immune verdict or a learned toxic motif.
type VerdictView struct {
	Cell CellID
	Accepted bool
	Reason string // "non-self" | "low fitness" | "membrane sealed"
	Toxic bool    // true: LearnToxic (learned motif)
}

// TickView (quorum): the state of a zone's signals at a tick.
type TickView struct {
	Gen, Tick int
	Stress, Stable int // signals received in the zone
}

// PoolRow (T): a pool.csv row, per generation.
type PoolRow struct {
	Gen       int
	Zone      string
	Fragments int
	Diversity float64
	AvgDonor  float64 // average fitness of the donors
	// Profile: the zone's MOST SUPPORTED emerging profile at this
	// generation ("" if none). This is the verification channel of the
	// tissue's acquired knowledge: before any wiring into evoGo's
	// repair correctors, the emerging forms must be READ here, with
	// their evidence (Support), per zone and per generation.
	Profile string
	// Support: the aggregated support of that profile across the
	// zone's harvested fragments (sum of the donors' supports).
	// Zero when Profile is empty — honest silence, never a fake 0.0.
	Support float64
}

// Start launches the actor (branched onto the coordinator, cf. D1).
// Test bench: no actor is started yet — the state is fed through the
// public hinge (RecordGenerationEnd), so Start is a no-op.
func (o *Observer) Start() { /* actor.Start() — cf. tissue lifecycle (roadmap D1) */ }

// Stop stops the actor and drains the mailbox (exports are safe afterwards).
func (o *Observer) Stop() { /* actor.Stop() — no actor running at test bench */ }

// What the Observer collects and renders:
// - Tissue & zones (Z): DOT graph — clusters = zones, nodes = cells
// (color = grafted Nucleus: VowelCell, VerbCell...)
// - Circulation (M): edges = HGT excretions, thickness ∝ porosity (P)
// - Immune verdicts (I): self/non-self journal + heat map
// of learned toxic motifs (LearnToxic)
// - Quorum sensing: time traces of stress/stability signals
// per zone (visible GN↔GV agreement!)
// - GE↔tissue flows (T): time series per zone: pool diversity
// and quality, per generation

// Record aggregates a copy of a message into the visual state. A pure
// function with respect to the tissue: no send, no blocking, no return.
// Test bench: the coordinator does not branch messages here yet; the
// switch below is ready to accept them the day it does.
func (o *Observer) Record(msg IMessage) {
	switch m := msg.(type) {
	case DifferentiationSignal:
		// A differentiation command issued by the host: stamp the
		// re-grafted zone with the host profile — visible in tissue.dot.
		if o.lastZones == nil {
			o.lastZones = make(map[string]zoneStat)
		}
		if m.Spec.NonTerminal != "" {
			stat := o.lastZones[m.Spec.NonTerminal]
			if m.Spec.Profile != "" {
				stat.profile = m.Spec.Profile
			}
			o.lastZones[m.Spec.NonTerminal] = stat
		}
	}
}

// RecordGenerationEnd: the public entry point for the hook — records
// a generation hinge (grafts performed, pool per zone).
// Delegates to record() after wrapping: the Observer only ever knows
// the hook through messages, never through live references.
//
// Test-bench aggregation: one PoolRow per zone per generation —
// the gene pool enrichment curve's raw material.
func (o *Observer) RecordGenerationEnd(
	gen int,
	grafted int,
	perZone map[string][]GeneFragment,
) {
	if o.lastZones == nil {
		o.lastZones = make(map[string]zoneStat)
	}

	for zone, fragments := range perZone {
		stat := zoneStat{fragments: len(fragments)}

		seen := make(map[string]bool)
		sum := 0.0
		profiles := make(map[string]float64)
		profileCount := make(map[string]int)
		for _, f := range fragments {
			seen[strings.Join(intsToStrings(f.Codons), ",")] = true
			sum += f.Fitness
			if f.Profile != "" {
				profiles[f.Profile] += f.Support
				profileCount[f.Profile]++
			}
		}
		if stat.fragments > 0 {
			stat.diversity = len(seen)
			stat.avgDonor = sum / float64(stat.fragments)
		}

		// The most supported emerging profile of the zone ("" if none).
		// The support is the MEAN per carrying fragment — the evidence
		// of a conjecture must not inflate with the number of cells
		// that hold it (a sum would read 3.84 where the tissue knows
		// 0.55: quantity is not quality).
		for p, s := range profiles {
			mean := s / float64(profileCount[p])
			if mean > stat.support {
				stat.profile, stat.support = p, mean
			}
		}

		o.lastZones[zone] = stat
		o.Pool = append(o.Pool, PoolRow{
			Gen:       gen,
			Zone:      zone,
			Fragments: stat.fragments,
			Diversity: float64(stat.diversity),
			AvgDonor:  stat.avgDonor,
			Profile:   stat.profile,
			Support:   stat.support,
		})
	}

	_ = grafted // per-graft traces arrive with the coordinator wiring (D1)
}

func (o *Observer) DoWork(ctx actor.Context) actor.WorkerStatus {

	// No mailbox wired at test bench: nothing to receive, end immediately.
	if o.Mbx == nil {
		return actor.WorkerEnd
	}

	select {
	case <-ctx.Done():
		return actor.WorkerEnd

	case msg := <-o.Mbx.ReceiveC():
		o.Record(msg) // aggregates into its visual state (no send, no blocking)
		return actor.WorkerContinue
	}

}

// ExportTissue: the tissue's graph in DOT (same conventions as best_ever.dot).
// Test bench: one node per ZONE — fragments harvested, average donor
// fitness and the emerging profile. Cell-level nodes and HGT edges
// arrive with the coordinator wiring (cf. roadmap D1).
func (o *Observer) ExportTissue(path string) error {
	var b strings.Builder
	b.WriteString("digraph tissue {\n")
	b.WriteString("  rankdir=LR;\n")
	b.WriteString("  node [shape=box, style=\"rounded,filled\", fillcolor=lightgray];\n")

	zones := make([]string, 0, len(o.lastZones))
	for zone := range o.lastZones {
		zones = append(zones, zone)
	}
	sort.Strings(zones) // determinism

	for _, zone := range zones {
		stat := o.lastZones[zone]
		label := fmt.Sprintf("%s\\nfragments: %d\\ndiversity: %d\\navg donor: %.3f",
			zone, stat.fragments, stat.diversity, stat.avgDonor)
		if stat.profile != "" {
			label += fmt.Sprintf("\\nprofile: %s (%.2f)", stat.profile, stat.support)
		}
		fmt.Fprintf(&b, "  %q [label=\"%s\"];\n", zone, label)
	}

	b.WriteString("}\n")
	return os.WriteFile(path, []byte(b.String()), 0644)
}

// ExportPoolMetrics: CSV of the pool metrics per zone and generation —
// the "gene pool enrichment curve", the measure of what the tissue
// BRINGS (no equivalent on the evoGo side). Since v0.3.0 the CSV also
// carries the EMERGING FORMS: the zone's most supported profile and
// its aggregated support, per generation. This is the pre-wiring
// verification channel — the acquired-immunity candidates (future
// repair enzymes of evoGo) must be read and audited HERE, with their
// evidence, before any correction circuit consumes them.
func (o *Observer) ExportPoolMetrics(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write([]string{"generation", "zone", "fragments", "diversity", "avg_donor_fitness", "profile", "support"}); err != nil {
		return err
	}

	rows := make([]PoolRow, len(o.Pool))
	copy(rows, o.Pool)
	sort.Slice(rows, func(i, j int) bool { // determinism
		if rows[i].Gen != rows[j].Gen {
			return rows[i].Gen < rows[j].Gen
		}
		return rows[i].Zone < rows[j].Zone
	})

	for _, r := range rows {
		// Honest silence on empty profiles: an empty cell reads as "no
		// emerging form at this generation", never as a zero-evidence
		// form. The support column follows the profile column — an
		// empty profile writes an empty support, not 0.0.
		support := ""
		if r.Profile != "" {
			support = fmt.Sprintf("%.4f", r.Support)
		}
		if err := w.Write([]string{
			fmt.Sprintf("%d", r.Gen),
			r.Zone,
			fmt.Sprintf("%d", r.Fragments),
			fmt.Sprintf("%.2f", r.Diversity),
			fmt.Sprintf("%.4f", r.AvgDonor),
			r.Profile,
			support,
		}); err != nil {
			return err
		}
	}
	return nil
}

// EmergingForms returns the distinct emerging profiles observed over
// the whole run, one row per (zone, profile) — the row of its LAST
// occurrence (the most consolidated evidence). This is the human-
// readable audit of the tissue's acquired knowledge: the candidates
// for evoGo's future repair correctors, with zone, form and support.
// Deterministic: sorted by zone then profile.
func (o *Observer) EmergingForms() []PoolRow {
	last := make(map[string]PoolRow) // "zone\x00profile" → last row
	for _, r := range o.Pool {
		if r.Profile == "" {
			continue
		}
		last[r.Zone+"\x00"+r.Profile] = r
	}
	out := make([]PoolRow, 0, len(last))
	for _, r := range last {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Zone != out[j].Zone {
			return out[i].Zone < out[j].Zone
		}
		return out[i].Profile < out[j].Profile
	})
	return out
}

// intsToStrings — small helper for the diversity fingerprint.
func intsToStrings(vals []int) []string {
	out := make([]string, len(vals))
	for i, v := range vals {
		out[i] = fmt.Sprintf("%d", v)
	}
	return out
}
