package dbaas

import (
	"os"
	"testing"

	mockDBaas "terraform-provider-infomaniak/internal/apis/dbaas/mock"
)

func TestMain(m *testing.M) {
	mockDBaas.ResetCache()
	Register()

	os.Exit(m.Run())
}
