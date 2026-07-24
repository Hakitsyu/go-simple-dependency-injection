# go-simple-dependency-injection

A dependency injection library for Go, based on .NET's.

## Usage

```go
container := di.NewContainer()

di.RegisterSingleton(container, func(c *di.Container) *Logger {
    return &Logger{}
})

di.RegisterScoped(container, func(c *di.Container) *Repository {
    return &Repository{logger: di.Resolve[*Logger](c)}
})

di.RegisterTransient(container, func(c *di.Container) *Service {
    return &Service{repo: di.Resolve[*Repository](c)}
})

svc := di.Resolve[*Service](container)
```

## Lifetimes

```go
di.RegisterTransient(container, factory) // new instance every resolve
di.RegisterScoped(container, factory)    // one instance per scope
di.RegisterSingleton(container, factory) // one instance for the container
di.RegisterInstance(container, &Config{}) // pre-built instance
```

## Interfaces

Type the factory's return as the interface and it registers against it:

```go
di.RegisterSingleton(container, func(c *di.Container) Greeter {
    return &EnglishGreeter{}
})

g := di.Resolve[Greeter](container)
```

## Scopes

```go
scope := container.CreateScope()
repo := di.Resolve[*Repository](scope)
```

## Resolving

```go
svc := di.Resolve[*Service](container)          // panics if missing
svc, ok := di.TryResolve[*Service](container)    // returns false if missing

svc = di.ResolveKeyed[*Sender](container, EmailKey)
svc, ok = di.TryResolveKeyed[*Sender](container, EmailKey)
```
