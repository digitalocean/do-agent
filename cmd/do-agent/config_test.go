package main

import (
	"testing"

	"github.com/digitalocean/do-agent/pkg/clients/roundtrippers"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckConfigValidatesBearerTokenFile(t *testing.T) {
	origToken, origFile, origAllow := config.bearerToken, config.bearerTokenFile, config.bearerTokenFileAllowCustomPath
	t.Cleanup(func() {
		config.bearerToken = origToken
		config.bearerTokenFile = origFile
		config.bearerTokenFileAllowCustomPath = origAllow
	})

	config.bearerToken = ""
	config.bearerTokenFileAllowCustomPath = false

	// A custom path is rejected unless the operator opts in.
	config.bearerTokenFile = "/etc/hostname"
	err := checkConfig()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "/etc/hostname")
	assert.Contains(t, err.Error(), roundtrippers.AllowedBearerTokenFilePath)

	// The standard Kubernetes service account token paths are accepted.
	config.bearerTokenFile = roundtrippers.AllowedBearerTokenFilePath
	require.NoError(t, checkConfig())

	config.bearerTokenFile = roundtrippers.AllowedBearerTokenFilePathRun
	require.NoError(t, checkConfig())

	// An empty path means "no bearer token file".
	config.bearerTokenFile = ""
	require.NoError(t, checkConfig())

	// Opting in restores the previous behaviour for custom paths.
	config.bearerTokenFile = "/etc/hostname"
	config.bearerTokenFileAllowCustomPath = true
	require.NoError(t, checkConfig())
}

func TestDisableCollectorsAddsCorrectFlags(t *testing.T) {
	// some params are added by init funcs in os files so reset it to test
	additionalParams = []string{}
	disabledCollectors = map[string]interface{}{}

	items := []string{"hello", "world"}
	flags := make([]string, len(items))
	for i, item := range items {
		flags[i] = disableCollectorFlag(item)
	}

	disableCollectors(items...)
	assert.EqualValues(t, flags, additionalParams)
}

func TestDisableCollectorsIsIdempotent(t *testing.T) {
	// some params are added by init funcs in os files so reset it to test
	additionalParams = []string{}
	disabledCollectors = map[string]interface{}{}

	items := []string{"hello", "world", "world"}
	flags := []string{
		disableCollectorFlag("hello"),
		disableCollectorFlag("world"),
	}

	disableCollectors(items...)
	assert.EqualValues(t, flags, additionalParams)
}

func TestConvertLabelPairs(t *testing.T) {

	sPtr := func(s string) *string { return &s }
	pairs := convertToLabelPairs([]string{"user_id:1234"})
	require.Equal(t, []*dto.LabelPair{{Name: sPtr("user_id"), Value: sPtr("1234")}}, pairs)

	pairs = convertToLabelPairs([]string{"user_id:1234", "dbaas_cluster_uuid:ruiheiuqhf"})
	require.Equal(t, []*dto.LabelPair{{Name: sPtr("user_id"), Value: sPtr("1234")}, {Name: sPtr("dbaas_cluster_uuid"), Value: sPtr("ruiheiuqhf")}}, pairs)

	pairs = convertToLabelPairs([]string{"user_id:12:34:56"})
	require.Equal(t, []*dto.LabelPair{{Name: sPtr("user_id"), Value: sPtr("12:34:56")}}, pairs)

	pairs = convertToLabelPairs([]string{})
	require.Empty(t, pairs)

	pairs = convertToLabelPairs(nil)
	require.Empty(t, pairs)
}

func TestInitAggregatorSpecs(t *testing.T) {
	aggregateSpecs := initAggregatorSpecs()
	require.Contains(t, aggregateSpecs, "sonar_cpu")
	require.Equal(t, []string{"cpu"}, aggregateSpecs["sonar_cpu"])
}
