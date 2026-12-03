package pgs

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The Dependents and Dependencies accessors lazily build and cache their
// results. They must be safe to call concurrently (eg, from modules or tests
// that fan out over the AST), which this test exercises. It is most useful with
// the race detector enabled, but also fails (instead of hanging) if the locking
// strategy deadlocks, which is the risk with recursive messages: populating the
// cache of one message populates the cache of the messages it depends on, which
// can lead back to the first.
func TestDependencyCaches_Concurrent(t *testing.T) {
	t.Parallel()

	// each test builds its own graph so that none of the caches are populated yet
	ast := ProcessCodeGeneratorRequestBidirectional(InitMockDebugger(), readCodeGenReq(t, "messages"))

	var (
		files []File
		msgs  []Message
		enums []Enum
	)

	for _, f := range ast.Targets() {
		files = append(files, f)
		msgs = append(msgs, f.AllMessages()...)
		enums = append(enums, f.AllEnums()...)
	}

	for _, p := range ast.Packages() {
		files = append(files, p.Files()...)
	}

	require.NotEmpty(t, files)
	require.NotEmpty(t, msgs)
	require.NotEmpty(t, enums)

	const workers = 16

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		w := w

		wg.Add(1)
		go func() {
			defer wg.Done()

			// start each worker at a different offset so that they populate
			// different caches first and overlap in as many ways as possible
			for i := range msgs {
				m := msgs[(i+w)%len(msgs)]
				_ = m.Dependencies()
				_ = m.Dependents()
			}

			for i := range enums {
				_ = enums[(i+w)%len(enums)].Dependents()
			}

			for i := range files {
				_ = files[(i+w)%len(files)].Dependents()
			}
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("timed out: the dependency caches appear to have deadlocked")
	}
}
