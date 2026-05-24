package main

import (
	"fmt"
	"os"

	"lab4/internal/config"
	"lab4/internal/output"
	"lab4/internal/reader"
	"lab4/internal/strategy"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	s, err := buildStrategy(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to build strategy: %v\n", err)
		os.Exit(1)
	}

	ctx := output.NewContext(s)
	defer ctx.Close()

	r := reader.New(cfg.Data.InputFile, cfg.Data.Limit)

	fmt.Printf("Strategy: %s | Reading: %s\n", cfg.Strategy, cfg.Data.InputFile)

	count := 0
	if err := r.Read(func(record map[string]string) error {
		count++
		return ctx.Output(record)
	}); err != nil {
		fmt.Fprintf(os.Stderr, "error processing records: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Done. Sent %d records via [%s] strategy.\n", count, cfg.Strategy)
}

func buildStrategy(cfg *config.Config) (strategy.OutputStrategy, error) {
	switch cfg.Strategy {
	case "console":
		return strategy.NewConsoleStrategy(), nil
	case "kafka":
		return strategy.NewKafkaStrategy(cfg.Kafka.Broker, cfg.Kafka.Topic), nil
	case "redis":
		return strategy.NewRedisStrategy(cfg.Redis.Addr, cfg.Redis.Key), nil
	default:
		return nil, fmt.Errorf("unknown strategy: %s", cfg.Strategy)
	}
}
