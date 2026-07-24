package di

import (
	"errors"
	"sync/atomic"
	"testing"
)

type counter struct{ serial int64 }

func countingFactory(created *int64) func(*Container) *counter {
	return func(c *Container) *counter {
		return &counter{serial: atomic.AddInt64(created, 1)}
	}
}

type serviceA struct{ id int }
type serviceB struct{ id int }

type greeter interface{ greet() string }

type englishGreeter struct{}

func (englishGreeter) greet() string { return "hello" }

type portugueseGreeter struct{}

func (portugueseGreeter) greet() string { return "olá" }

type repository struct{ serial int64 }
type userService struct{ repo *repository }

type langKey string

func (k langKey) String() string { return string(k) }

func mustPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic, but none occurred")
		}
	}()
	fn()
}

func TestTransientCreatesNewInstanceEachResolve(t *testing.T) {
	var created int64
	c := NewContainer()
	c.Register(NewRegistry(countingFactory(&created), Transient))

	a := Resolve[*counter](c)
	b := Resolve[*counter](c)

	if a == b {
		t.Fatal("transient returned the same instance")
	}
	if created != 2 {
		t.Fatalf("expected 2 creations, got %d", created)
	}
}

func TestTransientIsNewEvenAcrossScopes(t *testing.T) {
	var created int64
	root := NewContainer()
	root.Register(NewRegistry(countingFactory(&created), Transient))

	s1 := root.CreateScope()
	s2 := root.CreateScope()

	if Resolve[*counter](s1) == Resolve[*counter](s2) {
		t.Fatal("transient should not be shared across scopes")
	}
	if created != 2 {
		t.Fatalf("expected 2 creations, got %d", created)
	}
}

func TestSingletonIsSameInstanceAcrossResolves(t *testing.T) {
	var created int64
	c := NewContainer()
	c.Register(NewRegistry(countingFactory(&created), Singleton))

	first := Resolve[*counter](c)
	second := Resolve[*counter](c)
	if first != second {
		t.Fatal("singleton should return the same instance")
	}
	if created != 1 {
		t.Fatalf("singleton created %d times", created)
	}
}

func TestSingletonIsSharedAcrossScopes(t *testing.T) {
	var created int64
	root := NewContainer()
	root.Register(NewRegistry(countingFactory(&created), Singleton))

	fromRoot := Resolve[*counter](root)
	fromScope1 := Resolve[*counter](root.CreateScope())
	fromScope2 := Resolve[*counter](root.CreateScope())

	if fromRoot != fromScope1 || fromRoot != fromScope2 {
		t.Fatal("singleton should be the same across root and scopes")
	}
	if created != 1 {
		t.Fatalf("singleton created %d times", created)
	}
}

func TestScopedIsSameWithinAScope(t *testing.T) {
	var created int64
	root := NewContainer()
	root.Register(NewRegistry(countingFactory(&created), Scoped))

	scope := root.CreateScope()
	first := Resolve[*counter](scope)
	second := Resolve[*counter](scope)
	if first != second {
		t.Fatal("scoped should be the same within a scope")
	}
	if created != 1 {
		t.Fatalf("expected 1 creation in the scope, got %d", created)
	}
}

func TestScopedDiffersBetweenScopes(t *testing.T) {
	var created int64
	root := NewContainer()
	root.Register(NewRegistry(countingFactory(&created), Scoped))

	s1 := root.CreateScope()
	s2 := root.CreateScope()

	if Resolve[*counter](s1) == Resolve[*counter](s2) {
		t.Fatal("scoped should differ between distinct scopes")
	}
	if created != 2 {
		t.Fatalf("expected 2 creations (1 per scope), got %d", created)
	}
}

func TestScopedResolvedFromRootActsAsRootScope(t *testing.T) {
	var created int64
	root := NewContainer()
	root.Register(NewRegistry(countingFactory(&created), Scoped))

	fromRoot := Resolve[*counter](root)
	if fromRoot != Resolve[*counter](root) {
		t.Fatal("scoped on root should be cached (root scope)")
	}
	if fromRoot == Resolve[*counter](root.CreateScope()) {
		t.Fatal("child scope should have its own scoped instance")
	}
	if created != 2 {
		t.Fatalf("expected 2 creations (root + child), got %d", created)
	}
}

func TestManyScopesEachGetOwnScopedInstance(t *testing.T) {
	var created int64
	root := NewContainer()
	root.Register(NewRegistry(countingFactory(&created), Scoped))

	const n = 10
	seen := make(map[*counter]bool)
	for range n {
		inst := Resolve[*counter](root.CreateScope())
		if seen[inst] {
			t.Fatal("different scopes shared a scoped instance")
		}
		seen[inst] = true
	}
	if created != n {
		t.Fatalf("expected %d creations, got %d", n, created)
	}
}

func TestInstanceRegistryReturnsProvidedInstance(t *testing.T) {
	instance := &counter{serial: 99}
	c := NewContainer()
	c.Register(NewInstanceRegistry(instance, Singleton))

	if Resolve[*counter](c) != instance {
		t.Fatal("should return exactly the provided instance")
	}
}

func TestInstanceRegistryAlwaysSameValueEvenAsTransient(t *testing.T) {
	instance := &counter{serial: 7}
	c := NewContainer()
	c.Register(NewInstanceRegistry(instance, Transient))

	first := Resolve[*counter](c)
	second := Resolve[*counter](c)
	if first != second {
		t.Fatal("instance registry should always return the same value")
	}
}

func TestDistinctTypesDoNotCollide(t *testing.T) {
	c := NewContainer()
	c.Register(NewRegistry(func(*Container) *serviceA { return &serviceA{id: 1} }, Singleton))
	c.Register(NewRegistry(func(*Container) *serviceB { return &serviceB{id: 2} }, Singleton))

	if Resolve[*serviceA](c).id != 1 {
		t.Fatal("serviceA resolved incorrectly")
	}
	if Resolve[*serviceB](c).id != 2 {
		t.Fatal("serviceB resolved incorrectly")
	}
}

func TestResolveUnregisteredTypePanics(t *testing.T) {
	c := NewContainer()
	mustPanic(t, func() { _ = Resolve[*counter](c) })
}

func TestRegisterImplementationResolveByInterface(t *testing.T) {
	c := NewContainer()
	c.Register(NewRegistry(func(*Container) greeter { return englishGreeter{} }, Singleton))

	got := Resolve[greeter](c)
	if got.greet() != "hello" {
		t.Fatalf("greet = %q, expected \"hello\"", got.greet())
	}
}

func TestInterfaceAndConcreteAreDistinctIdentities(t *testing.T) {
	c := NewContainer()
	c.Register(NewRegistry(func(*Container) greeter { return englishGreeter{} }, Singleton))

	mustPanic(t, func() { _ = Resolve[englishGreeter](c) })
}

func TestMultipleImplementationsBehindDifferentInterfacesDoNotCollide(t *testing.T) {
	type farewell interface{ bye() string }
	c := NewContainer()
	c.Register(NewRegistry(func(*Container) greeter { return portugueseGreeter{} }, Singleton))

	if Resolve[greeter](c).greet() != "olá" {
		t.Fatal("greeter should resolve the PT implementation")
	}
	mustPanic(t, func() { _ = Resolve[farewell](c) })
}

func TestKeyedSameTypeDifferentKeysDoNotCollide(t *testing.T) {
	c := NewContainer()
	c.Register(NewKeyedRegistry(langKey("en"), func(*Container) greeter { return englishGreeter{} }, Singleton))
	c.Register(NewKeyedRegistry(langKey("pt"), func(*Container) greeter { return portugueseGreeter{} }, Singleton))

	if ResolveKeyed[greeter](c, langKey("en")).greet() != "hello" {
		t.Fatal("key \"en\" resolved incorrectly")
	}
	if ResolveKeyed[greeter](c, langKey("pt")).greet() != "olá" {
		t.Fatal("key \"pt\" resolved incorrectly")
	}
}

func TestKeyedAndUnkeyedSameTypeDoNotCollide(t *testing.T) {
	c := NewContainer()
	c.Register(NewRegistry(func(*Container) greeter { return englishGreeter{} }, Singleton))
	c.Register(NewKeyedRegistry(langKey("pt"), func(*Container) greeter { return portugueseGreeter{} }, Singleton))

	if Resolve[greeter](c).greet() != "hello" {
		t.Fatal("unkeyed greeter should resolve EN")
	}
	if ResolveKeyed[greeter](c, langKey("pt")).greet() != "olá" {
		t.Fatal("keyed greeter (pt) should resolve PT")
	}
}

func TestResolveKeyedWithUnknownKeyPanics(t *testing.T) {
	c := NewContainer()
	c.Register(NewKeyedRegistry(langKey("en"), func(*Container) greeter { return englishGreeter{} }, Singleton))

	mustPanic(t, func() { _ = ResolveKeyed[greeter](c, langKey("fr")) })
}

func TestNestedScopedDependencySharesTheSameScope(t *testing.T) {
	var repoCreated int64
	root := NewContainer()
	root.Register(NewRegistry(func(*Container) *repository {
		return &repository{serial: atomic.AddInt64(&repoCreated, 1)}
	}, Scoped))
	root.Register(NewRegistry(func(c *Container) *userService {
		return &userService{repo: Resolve[*repository](c)}
	}, Scoped))

	scope := root.CreateScope()
	svc := Resolve[*userService](scope)
	directRepo := Resolve[*repository](scope)

	if svc.repo != directRepo {
		t.Fatal("userService.repo should be the same repository from the scope")
	}
	if repoCreated != 1 {
		t.Fatalf("repository created %d times in the scope, expected 1", repoCreated)
	}
}

func TestSingletonDependingOnSingletonResolvesFromRoot(t *testing.T) {
	var repoCreated int64
	root := NewContainer()
	root.Register(NewRegistry(func(*Container) *repository {
		return &repository{serial: atomic.AddInt64(&repoCreated, 1)}
	}, Singleton))
	root.Register(NewRegistry(func(c *Container) *userService {
		return &userService{repo: Resolve[*repository](c)}
	}, Singleton))

	scope := root.CreateScope()
	svc := Resolve[*userService](scope)
	rootRepo := Resolve[*repository](root)

	if svc.repo != rootRepo {
		t.Fatal("singleton should share the repository from root")
	}
	if repoCreated != 1 {
		t.Fatalf("singleton repository created %d times", repoCreated)
	}
}

func TestScopedDependingOnSingletonSharesSingleton(t *testing.T) {
	var svcCreated int64
	root := NewContainer()
	root.Register(NewRegistry(func(*Container) *serviceA { return &serviceA{id: 1} }, Singleton))
	root.Register(NewRegistry(func(c *Container) *counter {
		_ = Resolve[*serviceA](c)
		return &counter{serial: atomic.AddInt64(&svcCreated, 1)}
	}, Scoped))

	s1 := root.CreateScope()
	s2 := root.CreateScope()
	singletonFromS1 := Resolve[*serviceA](s1)
	singletonFromS2 := Resolve[*serviceA](s2)

	_ = Resolve[*counter](s1)
	_ = Resolve[*counter](s2)

	if singletonFromS1 != singletonFromS2 {
		t.Fatal("the singleton should be shared across scopes")
	}
	if svcCreated != 2 {
		t.Fatalf("scoped created %d times, expected 2 (1 per scope)", svcCreated)
	}
}

func TestRegisterHelpersApplyLifetimes(t *testing.T) {
	c := NewContainer()
	RegisterSingleton(c, func(*Container) *serviceA { return &serviceA{id: 1} })
	RegisterScoped(c, func(*Container) *repository { return &repository{} })
	RegisterTransient(c, func(*Container) *serviceB { return &serviceB{id: 2} })

	singleton := Resolve[*serviceA](c)
	if singleton != Resolve[*serviceA](c) {
		t.Fatal("RegisterSingleton should behave as a singleton")
	}

	transient := Resolve[*serviceB](c)
	if transient == Resolve[*serviceB](c) {
		t.Fatal("RegisterTransient should behave as a transient")
	}

	scope := c.CreateScope()
	scoped := Resolve[*repository](scope)
	if scoped != Resolve[*repository](scope) {
		t.Fatal("RegisterScoped should be stable within a scope")
	}
	if scoped == Resolve[*repository](c.CreateScope()) {
		t.Fatal("RegisterScoped should differ between scopes")
	}
}

func TestRegisterInstanceHelper(t *testing.T) {
	instance := &counter{serial: 5}
	c := NewContainer()
	RegisterInstance(c, instance)

	if Resolve[*counter](c) != instance {
		t.Fatal("RegisterInstance should return the provided instance")
	}
}

func TestTryResolveReturnsInstanceWhenRegistered(t *testing.T) {
	instance := &counter{serial: 42}
	c := NewContainer()
	c.Register(NewInstanceRegistry(instance, Singleton))

	got, ok := TryResolve[*counter](c)
	if !ok {
		t.Fatal("expected ok=true for a registered type")
	}
	if got != instance {
		t.Fatal("TryResolve returned an unexpected instance")
	}
}

func TestTryResolveReturnsFalseWhenMissing(t *testing.T) {
	c := NewContainer()

	got, ok := TryResolve[*counter](c)
	if ok {
		t.Fatal("expected ok=false for an unregistered type")
	}
	if got != nil {
		t.Fatal("expected zero value on miss")
	}
}

func TestTryResolveKeyedReturnsFalseWhenMissing(t *testing.T) {
	c := NewContainer()
	c.Register(NewKeyedRegistry(langKey("en"), func(*Container) greeter { return englishGreeter{} }, Singleton))

	if _, ok := TryResolveKeyed[greeter](c, langKey("en")); !ok {
		t.Fatal("expected ok=true for a registered key")
	}
	if _, ok := TryResolveKeyed[greeter](c, langKey("fr")); ok {
		t.Fatal("expected ok=false for an unknown key")
	}
}

func TestResolvePanicsWithTypedError(t *testing.T) {
	c := NewContainer()

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic for unregistered type")
		}
		err, ok := r.(error)
		if !ok {
			t.Fatalf("expected panic value to be an error, got %T", r)
		}
		if !errors.Is(err, ErrNotRegistered) {
			t.Fatalf("expected ErrNotRegistered, got %v", err)
		}
		var resErr *ResolutionError
		if !errors.As(err, &resErr) {
			t.Fatalf("expected *ResolutionError, got %T", err)
		}
		if resErr.Identifier != RegistryIdentifierFor[*counter]() {
			t.Fatal("ResolutionError carries the wrong identifier")
		}
	}()

	_ = Resolve[*counter](c)
}

type graphLogger struct{ id int64 }

type graphDatabase struct {
	logger *graphLogger
	id     int64
}

type graphRepository struct {
	db *graphDatabase
	id int64
}

type graphService struct {
	repo   *graphRepository
	logger *graphLogger
	id     int64
}

func TestMultiLevelDependencyGraph(t *testing.T) {
	var loggerN, dbN, repoN, svcN int64

	root := NewContainer()
	RegisterSingleton(root, func(*Container) *graphLogger {
		return &graphLogger{id: atomic.AddInt64(&loggerN, 1)}
	})
	RegisterSingleton(root, func(c *Container) *graphDatabase {
		return &graphDatabase{
			logger: Resolve[*graphLogger](c),
			id:     atomic.AddInt64(&dbN, 1),
		}
	})
	RegisterScoped(root, func(c *Container) *graphRepository {
		return &graphRepository{
			db: Resolve[*graphDatabase](c),
			id: atomic.AddInt64(&repoN, 1),
		}
	})
	RegisterScoped(root, func(c *Container) *graphService {
		return &graphService{
			repo:   Resolve[*graphRepository](c),
			logger: Resolve[*graphLogger](c),
			id:     atomic.AddInt64(&svcN, 1),
		}
	})

	scope := root.CreateScope()
	svc := Resolve[*graphService](scope)

	if svc.repo == nil || svc.logger == nil || svc.repo.db == nil || svc.repo.db.logger == nil {
		t.Fatal("dependency graph has nil wiring")
	}

	logger := Resolve[*graphLogger](root)
	db := Resolve[*graphDatabase](root)

	if svc.logger != logger {
		t.Fatal("service.logger should be the singleton logger")
	}
	if svc.repo.db != db {
		t.Fatal("repository.db should be the singleton database")
	}
	if db.logger != logger {
		t.Fatal("database.logger should be the singleton logger")
	}
	if svc.repo != Resolve[*graphRepository](scope) {
		t.Fatal("service.repo should be the scope's repository")
	}

	if loggerN != 1 {
		t.Fatalf("logger built %d times, expected 1", loggerN)
	}
	if dbN != 1 {
		t.Fatalf("database built %d times, expected 1", dbN)
	}
	if repoN != 1 {
		t.Fatalf("repository built %d times in one scope, expected 1", repoN)
	}
	if svcN != 1 {
		t.Fatalf("service built %d times, expected 1", svcN)
	}

	scope2 := root.CreateScope()
	svc2 := Resolve[*graphService](scope2)

	if svc2.repo == svc.repo {
		t.Fatal("different scopes should have distinct repositories")
	}
	if svc2.logger != logger || svc2.repo.db != db {
		t.Fatal("singletons should be reused across scopes")
	}
	if loggerN != 1 || dbN != 1 {
		t.Fatalf("singletons rebuilt across scopes (logger=%d db=%d)", loggerN, dbN)
	}
	if repoN != 2 || svcN != 2 {
		t.Fatalf("scoped services should rebuild per scope (repo=%d svc=%d)", repoN, svcN)
	}
}
