package agent

// Status is a snapshot of local agent health, suitable for the `status`
// CLI command and for heartbeat payloads (extended in later milestones).
type Status struct {
	Version        string `json:"version"`
	UptimeSeconds  int64  `json:"uptimeSeconds"`
	Connected      bool   `json:"connected"`
	MockRuntimeUp  bool   `json:"mockRuntimeHealthy"`
	ActiveMocks    int    `json:"activeMocks"`
	ActiveTestRuns int    `json:"activeTestRuns"`
	QueuedResults  int    `json:"queuedResults"`
}
