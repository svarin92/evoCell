module github.com/svarin92/evoCell

go 1.27.1

// TEMPORARY local replace (debug of CorrectByAcquiredProfile, v1.4.0):
// resolved evoGo from the sibling local checkout. Now COMMENTED OUT
// for the v1.4.0 freeze: after pushing evoGo v1.3.1 + v1.4.0, run
// `go mod tidy` to pin the published version. Re-enable (uncomment)
// only for local-debug iterations on evoGo itself.
// replace github.com/svarin92/evoGo => ../evoGo

require (
	github.com/alecthomas/kong v1.16.1
	github.com/svarin92/evoGo v1.3.2-0.20261210172214-4b6b3861766c
	github.com/vladopajic/go-actor v1.2.0
)

require (
	github.com/alecthomas/participle/v2 v2.1.4 // indirect
	github.com/gammazero/deque v1.0.0 // indirect
	github.com/hashicorp/golang-lru v1.0.2 // indirect
)
