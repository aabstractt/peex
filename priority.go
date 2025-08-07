package peex

const (
	HighestPriority Priority = iota
	HighPriority
	NormalPriority
	LowestPriority
	LowPriority
	MonitorPriority
)

type Priority int
