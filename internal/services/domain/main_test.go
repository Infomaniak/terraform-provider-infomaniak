package domain

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// The acceptance harness reattaches providers by namespace and defaults
	// to hashicorp; without this the tests silently run the dev_overrides
	// binary instead of the provider built with the fake client.
	_ = os.Setenv("TF_ACC_PROVIDER_NAMESPACE", "Infomaniak")
	Register()

	os.Exit(m.Run())
}
