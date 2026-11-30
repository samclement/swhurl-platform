package apps

import "github.com/samclement/swhurl-platform/v2/kernel"

// Setting is one named change: the setting's name, and the kernel rule bound to the value a command or the console
// read. Team is the one app-level setting: it names the app's new team and reaches every environment, so it has no
// rule of its own.
type Setting struct {
	Name  string
	Team  string
	Apply func(kernel.InstanceSpec, kernel.ReleaseBundle) (kernel.InstanceSpec, error)
}

// AppLevel is whether the setting is the app's rather than one instance's.
func (s Setting) AppLevel() bool { return s.Team != "" }
