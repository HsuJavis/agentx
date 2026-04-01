package bootstrap

// TrustGate guards execution of privileged operations until trust is asserted.
type TrustGate struct {
	trusted bool
}

// NewTrustGate creates a new TrustGate in the untrusted state.
func NewTrustGate() *TrustGate {
	return &TrustGate{}
}

// AssertTrust marks the gate as trusted, allowing privileged operations.
func (t *TrustGate) AssertTrust() {
	t.trusted = true
}

// IsTrusted reports whether trust has been asserted.
func (t *TrustGate) IsTrusted() bool {
	return t.trusted
}
