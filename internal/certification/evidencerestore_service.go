package certification

type EvidenceRestoreIndex struct{ buckets map[string][]string }

func NewEvidenceRestoreIndex() *EvidenceRestoreIndex { return &EvidenceRestoreIndex{} }
func (i *EvidenceRestoreIndex) Restore(bucket, value string) {
	i.buckets[bucket] = append(i.buckets[bucket], value)
}
