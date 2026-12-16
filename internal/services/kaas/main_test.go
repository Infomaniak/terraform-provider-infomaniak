package kaas

import (
	"os"
	"testing"

	mockKaas "terraform-provider-infomaniak/internal/apis/kaas/mock"
)

func TestMain(m *testing.M) {
	mockKaas.ResetCache()
	Register()

	os.Exit(m.Run())
}
