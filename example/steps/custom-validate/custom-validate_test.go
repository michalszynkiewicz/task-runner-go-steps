package customvalidate

import "testing"

func TestRun(t *testing.T) {
	err := Run(Params{
		Strict:  true,
		Config:  "release",
		Retries: 3,
	})
	if err != nil {
		t.Fatalf("expected step to pass, got: %v", err)
	}
}

func TestRunFailsOnEmptyConfig(t *testing.T) {
	err := Run(Params{Strict: false})
	if err == nil {
		t.Fatal("expected error for empty config")
	}
}
