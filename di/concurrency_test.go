package di

import (
	"sync"
	"sync/atomic"
	"testing"
)

func runConcurrently(n int, fn func(i int)) {
	var wg sync.WaitGroup
	wg.Add(n)
	for i := range n {
		go func(i int) {
			defer wg.Done()
			fn(i)
		}(i)
	}
	wg.Wait()
}

const goroutines = 200

func TestSingletonConcurrentCreatesExactlyOnce(t *testing.T) {
	var created int64
	c := NewContainer()
	c.Register(NewRegistry(countingFactory(&created), Singleton))

	results := make([]*counter, goroutines)
	runConcurrently(goroutines, func(i int) {
		results[i] = Resolve[*counter](c)
	})

	if got := atomic.LoadInt64(&created); got != 1 {
		t.Fatalf("singleton created %d times under concurrency, expected 1", got)
	}
	for i, r := range results {
		if r != results[0] {
			t.Fatalf("goroutine %d got a different singleton instance", i)
		}
	}
}

func TestTransientConcurrentAllDistinct(t *testing.T) {
	var created int64
	c := NewContainer()
	c.Register(NewRegistry(countingFactory(&created), Transient))

	results := make([]*counter, goroutines)
	runConcurrently(goroutines, func(i int) {
		results[i] = Resolve[*counter](c)
	})

	if got := atomic.LoadInt64(&created); got != goroutines {
		t.Fatalf("expected %d creations, got %d", goroutines, got)
	}
	seen := make(map[*counter]bool, goroutines)
	for _, r := range results {
		if seen[r] {
			t.Fatal("transient returned a duplicate instance under concurrency")
		}
		seen[r] = true
	}
}

func TestConcurrentScopesAreIsolated(t *testing.T) {
	var created int64
	root := NewContainer()
	root.Register(NewRegistry(countingFactory(&created), Scoped))

	results := make([]*counter, goroutines)
	runConcurrently(goroutines, func(i int) {
		scope := root.CreateScope()
		first := Resolve[*counter](scope)
		second := Resolve[*counter](scope)
		if first != second {
			t.Errorf("inconsistent scoped instance within scope %d", i)
		}
		results[i] = first
	})

	if got := atomic.LoadInt64(&created); got != goroutines {
		t.Fatalf("expected %d scoped instances (1 per scope), got %d", goroutines, got)
	}
	seen := make(map[*counter]bool, goroutines)
	for _, r := range results {
		if seen[r] {
			t.Fatal("concurrent scopes shared a scoped instance")
		}
		seen[r] = true
	}
}

func TestSharedScopeConcurrentCreatesExactlyOnce(t *testing.T) {
	var created int64
	root := NewContainer()
	root.Register(NewRegistry(countingFactory(&created), Scoped))
	scope := root.CreateScope()

	results := make([]*counter, goroutines)
	runConcurrently(goroutines, func(i int) {
		results[i] = Resolve[*counter](scope)
	})

	if got := atomic.LoadInt64(&created); got != 1 {
		t.Fatalf("shared scoped created %d times, expected 1", got)
	}
	for i, r := range results {
		if r != results[0] {
			t.Fatalf("goroutine %d diverged in the shared scope", i)
		}
	}
}

func TestConcurrentDistinctSingletonsNoInterference(t *testing.T) {
	var aCreated, bCreated int64
	c := NewContainer()
	c.Register(NewRegistry(func(*Container) *serviceA {
		atomic.AddInt64(&aCreated, 1)
		return &serviceA{id: 1}
	}, Singleton))
	c.Register(NewRegistry(func(*Container) *serviceB {
		atomic.AddInt64(&bCreated, 1)
		return &serviceB{id: 2}
	}, Singleton))

	as := make([]*serviceA, goroutines)
	bs := make([]*serviceB, goroutines)
	runConcurrently(goroutines, func(i int) {
		if i%2 == 0 {
			as[i] = Resolve[*serviceA](c)
		} else {
			bs[i] = Resolve[*serviceB](c)
		}
	})

	if atomic.LoadInt64(&aCreated) != 1 || atomic.LoadInt64(&bCreated) != 1 {
		t.Fatalf("each singleton should be created once (a=%d b=%d)", aCreated, bCreated)
	}
	var firstA *serviceA
	var firstB *serviceB
	for i := range as {
		if i%2 == 0 {
			if firstA == nil {
				firstA = as[i]
			} else if as[i] != firstA {
				t.Fatal("serviceA diverged under concurrency")
			}
		} else {
			if firstB == nil {
				firstB = bs[i]
			} else if bs[i] != firstB {
				t.Fatal("serviceB diverged under concurrency")
			}
		}
	}
}

func TestConcurrentSingletonWithNestedDependency(t *testing.T) {
	var repoCreated, svcCreated int64
	root := NewContainer()
	root.Register(NewRegistry(func(*Container) *repository {
		return &repository{serial: atomic.AddInt64(&repoCreated, 1)}
	}, Singleton))
	root.Register(NewRegistry(func(c *Container) *userService {
		atomic.AddInt64(&svcCreated, 1)
		return &userService{repo: Resolve[*repository](c)}
	}, Singleton))

	results := make([]*userService, goroutines)
	runConcurrently(goroutines, func(i int) {
		results[i] = Resolve[*userService](root)
	})

	if atomic.LoadInt64(&repoCreated) != 1 {
		t.Fatalf("repository created %d times, expected 1", repoCreated)
	}
	if atomic.LoadInt64(&svcCreated) != 1 {
		t.Fatalf("userService created %d times, expected 1", svcCreated)
	}
	for i, r := range results {
		if r != results[0] {
			t.Fatalf("goroutine %d diverged on the nested singleton", i)
		}
	}
}
