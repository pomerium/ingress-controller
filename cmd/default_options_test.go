package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/volatiletech/null/v9"

	"github.com/pomerium/pomerium/config"
)

func makeTestBootstrapConfig(t *testing.T, args ...string) *config.Options {
	t.Helper()

	cmd := allCmd{Command: cobra.Command{Use: "all-in-one"}}
	require.NoError(t, cmd.setupFlags())
	require.NoError(t, cmd.ParseFlags(args))

	var p allCmdParam
	require.NoError(t, p.makeBootstrapConfig(t.Context(), cmd.allCmdOptions))
	return p.cfg.Options
}

func TestDefaultOptions(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		t.Setenv("REPLICAS", "1")
		t.Setenv("POD_NAME", "pomerium-0")

		o := makeTestBootstrapConfig(t)
		assert.Equal(t, null.StringFrom("pomerium-0"), o.DataBroker.ClusterNodeID)
		assert.Equal(t, null.StringFrom("pomerium-0"), o.DataBroker.ClusterLeaderID)
		assert.Len(t, o.DataBroker.ClusterNodes, 1)
		assert.Equal(t, null.StringFrom(":5999"), o.DataBroker.RaftBindAddress)
		assert.Equal(t, []string{"https://pomerium-0.pomerium-headless:5443"}, o.DataBroker.ServiceURLs)
		assert.Equal(t, new("*.pomerium-headless"), o.DeriveInternalDomainCert)
		assert.Equal(t, new(false), o.GRPCInsecure)
	})

	t.Run("multiple replicas", func(t *testing.T) {
		t.Setenv("REPLICAS", "3")
		t.Setenv("POD_NAME", "pomerium-1")

		o := makeTestBootstrapConfig(t)
		assert.Equal(t, null.StringFrom("pomerium-1"), o.DataBroker.ClusterNodeID)
		assert.False(t, o.DataBroker.ClusterLeaderID.Valid)
		assert.Len(t, o.DataBroker.ClusterNodes, 3)
		assert.Len(t, o.DataBroker.ServiceURLs, 3)
	})

	t.Run("explicit flags take precedence", func(t *testing.T) {
		t.Setenv("REPLICAS", "1")
		t.Setenv("POD_NAME", "pomerium-0")

		o := makeTestBootstrapConfig(t,
			"--databroker-service-urls=https://db.example.com",
			"--databroker-cluster-node-id=a",
			"--databroker-cluster-nodes=[{id: a, grpc_address: 'https://a.example.com'}, {id: b, grpc_address: 'https://b.example.com'}]",
			"--databroker-raft-bind-address=:6000",
			"--databroker-auto-tls=*.example.com",
		)
		assert.Equal(t, []string{"https://db.example.com"}, o.DataBroker.ServiceURLs)
		assert.Equal(t, null.StringFrom("a"), o.DataBroker.ClusterNodeID)
		assert.False(t, o.DataBroker.ClusterLeaderID.Valid)
		if assert.Len(t, o.DataBroker.ClusterNodes, 2) {
			assert.Equal(t, "a", o.DataBroker.ClusterNodes[0].ID)
		}
		assert.Equal(t, null.StringFrom(":6000"), o.DataBroker.RaftBindAddress)
		assert.Equal(t, new("*.example.com"), o.DeriveInternalDomainCert)
	})

	t.Run("partial override keeps other defaults", func(t *testing.T) {
		t.Setenv("REPLICAS", "1")
		t.Setenv("POD_NAME", "pomerium-0")

		o := makeTestBootstrapConfig(t, "--databroker-service-urls=https://db.example.com")
		assert.Equal(t, []string{"https://db.example.com"}, o.DataBroker.ServiceURLs)
		assert.Equal(t, null.StringFrom("pomerium-0"), o.DataBroker.ClusterNodeID)
		assert.Equal(t, null.StringFrom("pomerium-0"), o.DataBroker.ClusterLeaderID)
		assert.Len(t, o.DataBroker.ClusterNodes, 1)
	})
}

func TestGlobalSettingsDefault(t *testing.T) {
	t.Run("optional for controller", func(t *testing.T) {
		cmd := controllerCmd{}
		require.NoError(t, cmd.setupFlags())
		name, err := cmd.getGlobalSettings()
		require.NoError(t, err)
		assert.Nil(t, name)
	})

	t.Run("global for all-in-one", func(t *testing.T) {
		cmd := allCmd{}
		require.NoError(t, cmd.setupFlags())
		name, err := cmd.getGlobalSettings()
		require.NoError(t, err)
		if assert.NotNil(t, name) {
			assert.Equal(t, "global", name.Name)
		}
	})
}
