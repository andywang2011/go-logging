package logging

import (
	"testing"
)

func TestSetupFromConfig(t *testing.T) {
	cfg := Config{
		Output:    OutputStd,
		AsyncSync: true,
	}
	err := SetupFromConfig(cfg)
	if err != nil {
		t.Fatalf("SetupFromConfig err = %v", err)
	}
	t.Cleanup(func() { _ = Close() })
	if !IsSetup() {
		t.Error("IsSetup should be true")
	}
}

func TestSetupFromConfig_InvalidMaskField(t *testing.T) {
	cfg := Config{
		Output:     OutputStd,
		MaskFields: []string{"invalid-field!"},
	}
	err := SetupFromConfig(cfg)
	if err == nil {
		t.Error("expected error for invalid mask field")
	}
}
