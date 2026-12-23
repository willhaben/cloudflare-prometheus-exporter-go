package cloudflareapi

import "math"

// minRawSamplesForConfidence is the fewest sampled records that give a steady
// estimate; below it the relative error (~1/√n) is too large.
const minRawSamplesForConfidence = 10

// lowConfidence reports whether a sampled row is too thin for a steady estimate.
// count is already extrapolated, so the division recovers the sampled records.
func lowConfidence(count, sampleInterval float64) bool {
	return sampleInterval > 1 && math.Round(count/sampleInterval) < minRawSamplesForConfidence
}
