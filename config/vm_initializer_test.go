package config

import (
	"fmt"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// TestVMResumesALostCreate keeps the initializer that resumes a lost VM create on the VM resource of both scopes.
func TestVMResumesALostCreate(t *testing.T) {
	for scope, p := range map[string]*ujconfig.Provider{"cluster": GetProvider(), "namespaced": GetProviderNamespaced()} {
		fns := p.Resources["proxmox_virtual_environment_vm"].InitializerFns
		if len(fns) != 1 {
			t.Fatalf("%s: the VM resource has %d initializers, want 1", scope, len(fns))
		}
		if got := fmt.Sprintf("%T", fns[0](nil)); got != "*vmcreate.resumeLostCreate" {
			t.Errorf("%s: the VM resource's initializer is %s, want *vmcreate.resumeLostCreate", scope, got)
		}
	}
}
