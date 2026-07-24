package gosimpledependencyinjection

import "github.com/hakitsyu/go-simple-dependency-injection/di"

type HelloWorldService struct{}

func main() {
	container := di.NewContainer()

	di.RegisterTransient(container, func(c *di.Container) *HelloWorldService {
		return &HelloWorldService{}
	})

	_ = di.Resolve[*HelloWorldService](container)
}
