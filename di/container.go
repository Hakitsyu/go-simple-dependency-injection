package di

import "sync"

type lazyInstance struct {
	once  sync.Once
	value Dependency
}

type instances map[RegistryIdentifier]*lazyInstance

type Container struct {
	registries Registries
	singletons instances
	scoped     instances
	mu         sync.Mutex
	root       *Container
}

func NewContainer() *Container {
	return &Container{
		registries: NewRegistries(),
		singletons: instances{},
		scoped:     instances{},
	}
}

func (c *Container) rootContainer() *Container {
	if c.root == nil {
		return c
	}
	return c.root
}

func (c *Container) CreateScope() *Container {
	return &Container{
		scoped: instances{},
		root:   c.rootContainer(),
	}
}

func (c *Container) Register(registry *Registry) {
	c.rootContainer().registries.Add(registry.identifier, registry)
}

func RegisterTransient[T Dependency](c *Container, factory func(container *Container) T) *Registry {
	registry := NewRegistry(factory, Transient)
	c.Register(registry)
	return registry
}

func RegisterScoped[T Dependency](c *Container, factory func(container *Container) T) *Registry {
	registry := NewRegistry(factory, Scoped)
	c.Register(registry)
	return registry
}

func RegisterSingleton[T Dependency](c *Container, factory func(container *Container) T) *Registry {
	registry := NewRegistry(factory, Singleton)
	c.Register(registry)
	return registry
}

func RegisterInstance[T Dependency](c *Container, instance T) *Registry {
	registry := NewInstanceRegistry(instance, Singleton)
	c.Register(registry)
	return registry
}

func (c *Container) slotFor(cache instances, id RegistryIdentifier) *lazyInstance {
	c.mu.Lock()
	slot, ok := cache[id]
	if !ok {
		slot = &lazyInstance{}
		cache[id] = slot
	}
	c.mu.Unlock()
	return slot
}

func (c *Container) resolve(id RegistryIdentifier) (Dependency, error) {
	root := c.rootContainer()

	registry := root.registries.Find(id)
	if registry == nil {
		return nil, &ResolutionError{Identifier: id, Reason: ErrNotRegistered}
	}

	switch registry.lifetime {
	case Transient:
		return registry.factory(c), nil
	case Scoped:
		slot := c.slotFor(c.scoped, id)
		slot.once.Do(func() { slot.value = registry.factory(c) })
		return slot.value, nil
	case Singleton:
		slot := root.slotFor(root.singletons, id)
		slot.once.Do(func() { slot.value = registry.factory(root) })
		return slot.value, nil
	default:
		return nil, &ResolutionError{Identifier: id, Reason: ErrUnknownLifetime}
	}
}

func Resolve[T Dependency](c *Container) T {
	value, err := c.resolve(RegistryIdentifierFor[T]())
	if err != nil {
		panic(err)
	}
	return value.(T)
}

func TryResolve[T Dependency](c *Container) (T, bool) {
	value, err := c.resolve(RegistryIdentifierFor[T]())
	if err != nil {
		var zero T
		return zero, false
	}
	return value.(T), true
}

func ResolveKeyed[T Dependency](c *Container, key RegistryKey) T {
	value, err := c.resolve(KeyedRegistryIdentifierFor[T](key))
	if err != nil {
		panic(err)
	}
	return value.(T)
}

func TryResolveKeyed[T Dependency](c *Container, key RegistryKey) (T, bool) {
	value, err := c.resolve(KeyedRegistryIdentifierFor[T](key))
	if err != nil {
		var zero T
		return zero, false
	}
	return value.(T), true
}
