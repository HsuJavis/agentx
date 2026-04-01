package bootstrap

// Phase represents a discrete stage of the application bootstrap process.
type Phase int

const (
	PhaseCLIParse Phase = iota
	PhaseConfig
	PhaseEnvGuard
	PhasePrefetch
	PhaseTrustGate
	PhaseSetup
	PhaseDeferredInit
	PhaseModeRoute
	PhaseQueryLoop
)

var phaseNames = [...]string{
	"cli_parse",
	"config",
	"env_guard",
	"prefetch",
	"trust_gate",
	"setup",
	"deferred_init",
	"mode_route",
	"query_loop",
}

func (p Phase) String() string {
	if int(p) < len(phaseNames) {
		return phaseNames[p]
	}
	return "unknown"
}
