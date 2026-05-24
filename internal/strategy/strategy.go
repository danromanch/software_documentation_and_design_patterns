package strategy

type OutputStrategy interface {
	Send(record map[string]string) error
	Close() error
}
