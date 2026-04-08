package stepkit

// workflow types shared between runners.

type workflow struct {
	Steps []stepEntry_ `yaml:"steps"`
}

type stepEntry_ struct {
	Step stepDef `yaml:"step"`
}

type stepDef struct {
	Name      string         `yaml:"name"`
	Extension string         `yaml:"extension"`
	Params    map[string]any `yaml:"params"`
}
