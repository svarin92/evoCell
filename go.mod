module github.com/svarin92/evoCell

go 1.27.1

// LOCAL replace (v0.2.0 closure, Dec 2026): evoGo is resolved from the
// sibling local checkout so the v1.4.7 contracts
// (IAcquiredImmunityReporter, ICellularFragmentSource) are picked up
// live. PUSH SEQUENCE: evoGo v1.4.7 must be tagged and published FIRST;
// then REMOVE this replace and run `go mod tidy` before pushing evoCell
// v0.2.0.
// replace github.com/svarin92/evoGo => ../evoGo

require (
	github.com/alecthomas/kong v1.16.1
	github.com/svarin92/evoGo v1.4.7
	github.com/vladopajic/go-actor v1.2.0
)

require (
	github.com/alecthomas/participle/v2 v2.1.4 // indirect
	github.com/gammazero/deque v1.0.0 // indirect
	github.com/hashicorp/golang-lru v1.0.2 // indirect
)
