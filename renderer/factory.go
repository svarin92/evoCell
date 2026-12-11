// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package renderer

// NewObserver builds the Observer. The hook (adapter.go) holds it
// and feeds it at the generation hinges; the application binary
// exports it at the end of the run — never the cells.
func NewObserver(cfg Config) *Observer {
	return &Observer{Zones: make(map[string]*ZoneView)}
}
