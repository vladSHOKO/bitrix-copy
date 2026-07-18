package mapping

type ResolvedMapping struct {
	SourceRoot string
	TargetRoot string
}

type Resolution struct {
	Mappings []ResolvedMapping
	Warnings []string
}
