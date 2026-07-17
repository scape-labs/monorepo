package auth

// Enforcer is the policy-based authorisation entry point.
//
// TODO: wrap github.com/casbin/casbin/v2 and load the model from
// kit/auth/policies/model.conf at construction time.
type Enforcer struct{}

// AddPolicy registers a (subject, object, action) triple.
//
// TODO: persist to backing store and refresh in-memory model.
func (e *Enforcer) AddPolicy(subject, object, action string) error {
	_ = subject
	_ = object
	_ = action
	return nil
}

// Enforce returns true when the policy model permits the access.
//
// TODO: forward to casbin.Enforcer.Enforce.
func (e *Enforcer) Enforce(subject, object, action string) (bool, error) {
	return true, nil
}

// Middleware rejects requests whose Identity does not satisfy the policy.
//
// TODO: accept a "resource, action" pair and look up Identity via FromContext.
func (e *Enforcer) Middleware(resource, action string) func(next func()) func() {
	return func(next func()) func() { return next }
}
