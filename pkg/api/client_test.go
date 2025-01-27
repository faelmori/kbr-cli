package api

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestKuberoClient_Init(t *testing.T) {
	client := NewKuberoClient("http://example.com", "test-token")
	assert.NotNil(t, client)
	assert.Equal(t, "http://example.com", client.baseURL)
	assert.Equal(t, "test-token", client.bearerToken)
}

func TestKuberoClient_DeployPipeline(t *testing.T) {
	client := NewKuberoClient("http://example.com", "test-token")
	pipeline := PipelineCRD{
		Spec: PipelineSpec{
			Name: "test-pipeline",
		},
	}
	res, err := client.DeployPipeline(pipeline)
	assert.NoError(t, err)
	assert.NotNil(t, res)
}

func TestKuberoClient_DeployApp(t *testing.T) {
	client := NewKuberoClient("http://example.com", "test-token")
	app := AppCRD{
		Spec: AppSpec{
			Name: "test-app",
		},
	}
	res, err := client.DeployApp(app)
	assert.NoError(t, err)
	assert.NotNil(t, res)
}
