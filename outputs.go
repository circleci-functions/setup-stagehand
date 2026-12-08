package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
)

const outputChromePath = "chrome-path"

// outputs are the values install and run hand to later steps in the job, read
// with ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: outputChromePath, Type: "string", Description: "Path of the Chrome that Stagehand drives, the same value install exports as CHROME_PATH."},
}

// setOutputs sets the outputs for a Chrome that was put on the job. A run
// outside a job is not an error.
func setOutputs(ctx context.Context, client *sdk.Client, chromePath string) error {
	return setOutput(ctx, client, outputChromePath, chromePath)
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
