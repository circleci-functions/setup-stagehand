package main

import (
	"context"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk/sdktest"
)

func TestSetOutputs(t *testing.T) {
	srv := sdktest.NewServer(t)
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), "/opt/chrome/chrome"))
	assert.Check(t, cmp.DeepEqual(srv.Outputs(), map[string]any{"chrome-path": "/opt/chrome/chrome"}))
}

func TestOutputsAreDeclared(t *testing.T) {
	srv := sdktest.NewServer(t)
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), "/opt/chrome/chrome"))
	declared := map[string]bool{}
	for _, o := range outputs {
		declared[o.Name] = true
	}
	for name := range srv.Outputs() {
		assert.Check(t, declared[name], "output %q is set but not declared", name)
	}
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-stagehand", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
