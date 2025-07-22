package peex

const (
	HighestPriority priority = iota
	HighPriority
	LowestPriority
	LowPriority
	NormalPriority
	MonitorPriority
)

type priority int
