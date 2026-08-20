package certification

type EvidenceRestoreIndex struct{ buckets map[string][]string }

func NewEvidenceRestoreIndex() *EvidenceRestoreIndex {
	return &EvidenceRestoreIndex{buckets: make(map[string][]string)}
}
func (i *EvidenceRestoreIndex) Restore(bucket, value string) {
	if i.buckets == nil {
		i.buckets = make(map[string][]string)
	}
	i.buckets[bucket] = append(i.buckets[bucket], value)
}
