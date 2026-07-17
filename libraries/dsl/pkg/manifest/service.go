package manifest

// Service is the core/v1 Service produced by the compiler.
//
// TODO: align with corev1.ServiceSpec; today this is a minimal placeholder.
type Service struct {
	Name      string
	Namespace string
	Ports     []int32
}
