package peex

const (
	HighestPriority Priority = iota
	HighPriority
	LowestPriority
	LowPriority
	NormalPriority
	MonitorPriority
)

type Priority int
