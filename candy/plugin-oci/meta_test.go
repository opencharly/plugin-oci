package oci

import (
	"context"
	"testing"
)

// wantCalver is the expected derived identity; the injected run overrides it with
// -ldflags '-X github.com/opencharly/plugin-oci/candy/plugin-oci.wantCalver=...'.
var wantCalver = "(devel)"

// TestNewMetaDerivedCalver is the shipped C11 assertion for the derived plugin identity: NewMeta
// (no FromModule) emits the builder-injected PluginVersion when present, else the documented
// (devel) value. A tree that hard-codes the Calver literal fails this assertion.
func TestNewMetaDerivedCalver(t *testing.T) {
	c, err := NewMeta().Describe(context.Background(), nil)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	t.Logf("PluginMeta Calver = %q (want %q)", c.Calver, wantCalver)
	if c.Calver != wantCalver {
		t.Fatalf("PluginMeta.Calver = %q, want %q (derived identity; a hard-coded literal fails here)", c.Calver, wantCalver)
	}
}
