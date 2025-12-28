package types

type Job struct {
	metadata map[string]string
	executor func() error
	name string
}