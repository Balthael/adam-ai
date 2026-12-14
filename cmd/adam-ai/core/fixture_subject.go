package core

// FixtureReviewSubject uses U5's canonical digest and binds the entire U4
// engagement, not just its Scope version. A digest alone grants no authority.
func FixtureReviewSubject(e Engagement, requestAndProvider any) string {
	return digest(struct {
		Schema     string
		Engagement Engagement
		Operation  any
	}{"fixture-http-review/v1", e, requestAndProvider})
}
