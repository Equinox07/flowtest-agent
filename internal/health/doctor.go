package health

import (
	"github.com/deeperlabs-tech/flowtest-agent/internal/config"
)

// DoctorReport aggregates the results of every diagnostic check.
type DoctorReport struct {
	Results []CheckResult `json:"results"`
}

// AllPassed reports whether every check in the report passed.
func (r DoctorReport) AllPassed() bool {
	for _, res := range r.Results {
		if !res.Passed {
			return false
		}
	}
	return true
}

// RunDoctor executes the given checks against cfg and returns a report.
// Additional checks (cloud DNS resolution, gateway connectivity, certificate
// validity, agent version compatibility) are added in later milestones.
func RunDoctor(cfg *config.Config, checks []Check) DoctorReport {
	report := DoctorReport{Results: make([]CheckResult, 0, len(checks))}
	for _, check := range checks {
		report.Results = append(report.Results, check(cfg))
	}
	return report
}
