package manifest

// NetworkPolicy is the networking.k8s.io/v1 NetworkPolicy produced from the
// egress block.
//
// TODO: align with netv1.NetworkPolicySpec.
type NetworkPolicy struct {
	Name      string
	Namespace string
	Egress    []string // placeholder for the egress rule list
}
