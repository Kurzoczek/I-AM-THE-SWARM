package main

// Older jobs only stored network addresses. New jobs also persist device IDs,
// so that replacement by another device at the same address invalidates a run.
func rpcOwners(j *Job, reports map[string]*Report) []string {
	if len(j.RPC) == 0 {
		return nil
	}
	if len(j.RPCNodes) == len(j.RPC) {
		return j.RPCNodes
	}
	owners := make([]string, len(j.RPC))
	for i, ep := range j.RPC {
		for id, r := range reports {
			if ep != "" && r != nil && r.RPC == ep {
				owners[i] = id
				break
			}
		}
	}
	return owners
}

// A busy, hot or charging RPC worker can still serve an existing assignment.
// Only loss of its heartbeat or of its actual endpoint invalidates that split.
func lostHelper(st *State, j *Job, reports map[string]*Report, alive func(string) bool) string {
	for i, id := range rpcOwners(j, reports) {
		if id == "" {
			return "brak połączenia z pomocnikiem RPC"
		}
		if r := reports[id]; r == nil || !alive(id) || r.RPC != j.RPC[i] {
			return "rozłączono RPC na urządzeniu " + st.nodeName(id)
		}
	}
	return ""
}

func (c *pickCtx) validLayout(head string, eps []string) bool {
	for _, id := range rpcOwners(&Job{RPC: eps}, c.reports) {
		r := c.reports[id]
		if id == "" || r == nil || !c.alive(id) || !r.Accepting || (id != head && c.busy[id] >= max(1, r.Slots)) {
			return false
		}
	}
	return true
}
