package telemetry

type About struct {
	Name     string
	Version  string
	Renderer string

	Major int
	Minor int
	Core  bool
}

func (a About) AtLeast(major int, minor int) bool {
	if a.Major != major {
		return a.Major > major
	}

	return a.Minor >= minor
}
