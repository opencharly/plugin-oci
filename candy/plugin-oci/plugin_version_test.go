package oci

import (
	"context"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// TestNewMetaServesTheDerivedVersion proves the plugin carries no version literal: Describe
// reports the sdk's derived identity, so this test compiles only against the derived-version
// sdk and fails on the previous pin.
func TestNewMetaServesTheDerivedVersion(t *testing.T) {
	old := sdk.PluginVersion
	defer func() { sdk.PluginVersion = old }()
	sdk.PluginVersion = "vTEST-wave"

	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if got := caps.GetCalver(); got != "vTEST-wave" {
		t.Fatalf("Describe Calver = %q, want the injected version vTEST-wave", got)
	}
}
