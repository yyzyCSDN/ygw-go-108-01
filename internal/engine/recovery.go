package engine

func LatestBySeq(statuses []Status) []Status {
	byID := make(map[string]Status)
	for _, status := range statuses {
		previous, ok := byID[status.ID]
		if !ok || status.Seq >= previous.Seq {
			byID[status.ID] = status
		}
	}
	out := make([]Status, 0, len(byID))
	for _, status := range byID {
		out = append(out, status)
	}
	return out
}
