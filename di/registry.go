package di

import (
	"fmt"
	"reflect"
)

type Lifetime int

const (
	Transient Lifetime = iota
	Scoped
	Singleton
)

type Factory = func(container *Container) Dependency

func newInstanceFactory(dependency Dependency) Factory {
	return func(container *Container) Dependency { return dependency }
}

type Registry struct {
	identifier RegistryIdentifier
	factory    Factory
	lifetime   Lifetime
}

func makeRegistry(id RegistryIdentifier, factory Factory, lifetime Lifetime) *Registry {
	return &Registry{identifier: id, factory: factory, lifetime: lifetime}
}

func typedFactory[T Dependency](factory func(container *Container) T) Factory {
	return func(container *Container) Dependency { return factory(container) }
}

func NewRegistry[T Dependency](factory func(container *Container) T, lifetime Lifetime) *Registry {
	return makeRegistry(RegistryIdentifierFor[T](), typedFactory(factory), lifetime)
}

func NewKeyedRegistry[T Dependency](key RegistryKey, factory func(container *Container) T, lifetime Lifetime) *Registry {
	return makeRegistry(KeyedRegistryIdentifierFor[T](key), typedFactory(factory), lifetime)
}

func NewInstanceRegistry[T Dependency](instance T, lifetime Lifetime) *Registry {
	return makeRegistry(RegistryIdentifierFor[T](), newInstanceFactory(instance), lifetime)
}

func NewKeyedInstanceRegistry[T Dependency](key RegistryKey, instance T, lifetime Lifetime) *Registry {
	return makeRegistry(KeyedRegistryIdentifierFor[T](key), newInstanceFactory(instance), lifetime)
}

type RegistryKey = fmt.Stringer

type RegistryIdentifier struct {
	tpe reflect.Type
	key RegistryKey
}

func RegistryIdentifierFor[T Dependency]() RegistryIdentifier {
	return RegistryIdentifier{tpe: reflect.TypeFor[T]()}
}

func KeyedRegistryIdentifierFor[T Dependency](key RegistryKey) RegistryIdentifier {
	return RegistryIdentifier{tpe: reflect.TypeFor[T](), key: key}
}

func (id RegistryIdentifier) String() string {
	if id.key == nil {
		return id.tpe.String()
	}
	return id.tpe.String() + "#" + id.key.String()
}

type Registries map[RegistryIdentifier]*Registry

func NewRegistries() Registries {
	return Registries{}
}

func (r Registries) Add(id RegistryIdentifier, registry *Registry) {
	r[id] = registry
}

func (r Registries) Find(id RegistryIdentifier) *Registry {
	return r[id]
}

func FindRegistry[T Dependency](registries Registries) *Registry {
	return registries.Find(RegistryIdentifierFor[T]())
}

func FindKeyedRegistry[T Dependency](registries Registries, key RegistryKey) *Registry {
	return registries.Find(KeyedRegistryIdentifierFor[T](key))
}
