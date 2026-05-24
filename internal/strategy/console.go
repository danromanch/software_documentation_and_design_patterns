package strategy

import "fmt"

type ConsoleStrategy struct{}

func NewConsoleStrategy() *ConsoleStrategy {
	return &ConsoleStrategy{}
}

func (s *ConsoleStrategy) Send(record map[string]string) error {
	fmt.Println(record)
	return nil
}

func (s *ConsoleStrategy) Close() error {
	return nil
}
