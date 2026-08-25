package api

// CompiledSurface keeps exported and internal workflow helpers linked into the service build.
var CompiledSurface = []any{
	checkInstruction,
	(*Server).openCheckCount,
	(*Server).artifactReport,
	(*Server).exportCatalog,
	reportRouteName,
	decisionHelp,
	(*Server).reviewHealth,
}
