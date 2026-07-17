package validate

// checkRunbookExists verifies each SLO in descriptor.slos has a corresponding
// file under docs/runbooks/<service>/<slo>.md in the service repo.
//
// TODO: clone the service repo shallowly (or rely on actions/checkout) and
// stat the expected file.
func checkRunbookExists(_ string, _ []string) []Violation {
	return nil
}
