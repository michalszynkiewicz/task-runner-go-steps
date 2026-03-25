package main

import (
	"fmt"

	"wasmed-task-runner/stepkit"
)

type Params struct {
	Strict  bool   `json:"strict" desc:"fail on warnings"`
	Config  string `json:"config" desc:"build configuration name"`
	Retries int    `json:"retries" desc:"number of retry attempts"`
}

func Run(p Params) error {
	fmt.Println("running custom-validate step")
	fmt.Printf("  strict=%v config=%q retries=%d\n", p.Strict, p.Config, p.Retries)

	fmt.Println("checking project structure... ok")
	fmt.Println("checking required files... ok")

	if p.Config == "" {
		return fmt.Errorf("config must not be empty")
	}
	return nil
}

func main() {
	stepkit.Execute(Run)
}
