package validate

// checkEgressCoverage greps the service's code for outbound hostnames and
// compares them against the egress block. Any hostname used in the code but
// not declared in egress is a violation.
//
// TODO: implement by spawning ripgrep over the code glob and diffing the
// extracted hostnames against egress.targets.
func checkEgressCoverage(_ string, _ []string) []Violation {
	return nil
}
