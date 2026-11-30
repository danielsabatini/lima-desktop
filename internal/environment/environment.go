package environment

// Readiness tells whether the environment can manage instances.
type Readiness string

// Possible values of Readiness.
const (
	Ready               Readiness = "Ready"
	LimaMissing         Readiness = "LimaMissing"
	LimaInaccessible    Readiness = "LimaInaccessible"
	LimaIncompatible    Readiness = "LimaIncompatible"
	PrerequisiteMissing Readiness = "PrerequisiteMissing"
)

// Status is the situation of one prerequisite.
type Status string

// Possible values of Status. BelowRecommended is only a warning.
const (
	Present          Status = "Present"
	Missing          Status = "Missing"
	Inaccessible     Status = "Inaccessible"
	Incompatible     Status = "Incompatible"
	BelowRecommended Status = "BelowRecommended"
)

// Names of the prerequisites.
const (
	LimaName = "Lima"
	QEMUName = "QEMU"
)

// Guidance tells the user how to solve a problem, based only on official
// documentation. The application shows the commands and never runs them.
type Guidance struct {
	Summary  string
	Commands []string
	// RequiresAdmin marks commands that need administrator privileges.
	RequiresAdmin    bool
	DocumentationURL string
}

// Prerequisite is a component needed to use Lima.
type Prerequisite struct {
	Name     string
	Required bool
	Status   Status
	// DetectedVersion is empty if unknown.
	DetectedVersion string
	// Problem explains a status other than Present.
	Problem string
	// Guidance is nil if the status is Present.
	Guidance *Guidance
}

// Environment is the host and its Lima installation.
type Environment struct {
	HostOS   string
	HostArch string
	// LimactlPath, LimaVersion, LimaHome and VMTypes are empty if Lima could not
	// be queried.
	LimactlPath string
	LimaVersion string
	LimaHome    string
	VMTypes     []string
	Readiness   Readiness
	// Prerequisites lists Lima first, then the default driver of the host.
	Prerequisites []Prerequisite
}

// Warnings returns the problems that do not prevent the use of Lima.
func (e Environment) Warnings() []string {
	var warnings []string
	for _, prerequisite := range e.Prerequisites {
		if prerequisite.Status == BelowRecommended {
			warnings = append(warnings, prerequisite.Problem)
		}
	}
	return warnings
}
