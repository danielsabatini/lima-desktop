//go:build integration

package lima

// IntegrationRunner gives the tests of package lima_test the isolated Lima of
// the integration tests.
var IntegrationRunner = integrationRunner

// CreateStoppedInstance creates a stopped instance from an empty local image so
// tests that never boot the VM do not download anything from the network.
var CreateStoppedInstance = createInstance
