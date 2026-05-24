package output

import "lab4/internal/strategy"

type Context struct {
	strategy strategy.OutputStrategy
}

func NewContext(s strategy.OutputStrategy) *Context {
	return &Context{strategy: s}
}

func (c *Context) SetStrategy(s strategy.OutputStrategy) {
	c.strategy = s
}

func (c *Context) Output(record map[string]string) error {
	return c.strategy.Send(record)
}

func (c *Context) Close() error {
	return c.strategy.Close()
}
