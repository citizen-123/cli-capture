//go:build linux

package main

import (
	"os"
	"testing"

	"github.com/citizen-123/cli-capture/internal/runner"
)

func TestAutomaticTransparentApplySelectsTargetCredentials(t *testing.T) {
	resolved, err := runner.LookupUserCredentials(os.Getuid())
	if err != nil {
		t.Fatalf("resolve current test user: %v", err)
	}
	lookedUpUID := -1
	credentials, err := transparentTargetCredentialsWithLookup(
		"127.0.0.1:8081",
		true,
		1500,
		func(uid int) (*runner.UserCredentials, error) {
			lookedUpUID = uid
			return resolved, nil
		},
	)
	if err != nil {
		t.Fatalf("transparentTargetCredentials: %v", err)
	}
	if credentials == nil || lookedUpUID != 1500 {
		t.Fatalf("automatic transparent apply selected credentials %v after looking up uid %d", credentials, lookedUpUID)
	}
}
