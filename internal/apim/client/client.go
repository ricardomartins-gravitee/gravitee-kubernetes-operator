// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package client

import (
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/http"
)

const (
	envPath = "/environments"
	orgPath = "/organizations"
)

// Client is the client for a given instance of the Gravitee.io Management API
// The client is created once per reconcile and API context and reused for all the operations
// of a reconcile cycle, using the reconcile context.Context.
type Client struct {
	// HTTP is the HTTP client used to communicate with the Gravitee.io Management API
	HTTP *http.Client
	// URLs contains URLs targeting the organization and environment of the client
	URLs *URLs
}

// URLs contains URLs targeting the organization and environment of the client.
type URLs struct {
	Org        *http.URL
	EnvV1      *http.URL
	EnvV2      *http.URL
	Automation *http.URL
	// GammaAim is the Agent Management module. Kinds the Automation API does not serve are reconciled here.
	GammaAim *http.URL
	// GammaEnv is the Gamma environment root. Guardrails live here, not under the aim module.
	GammaEnv *http.URL
	// GammaObservability serves dashboards.
	GammaObservability *http.URL
	// GammaPlatform serves the link from Agent Management to Access Management.
	GammaPlatform *http.URL
	// GammaAuthz serves Authorization Management, including the Access Management principal sync.
	GammaAuthz *http.URL
}

// EnvV1Target returns a new URL with the given path appended to the environment URL.
func (client *Client) EnvV1Target(path string) *http.URL {
	return client.URLs.EnvV1.WithPath(path)
}

// EnvV2Target returns a new URL with the given path appended to the environment URL.
func (client *Client) EnvV2Target(path string) *http.URL {
	return client.URLs.EnvV2.WithPath(path)
}

// OrgTarget returns a new URL with the given path appended to the organization URL.
func (client *Client) OrgTarget(path string) *http.URL {
	return client.URLs.Org.WithPath(path)
}

// AutomationTarget returns a new URL with the given path appended to the environment URL.
func (client *Client) AutomationTarget(path string) *http.URL {
	return client.URLs.Automation.WithPath(path)
}

// GammaAimTarget returns a new URL with the given path appended to the Agent Management module.
func (client *Client) GammaAimTarget(path string) *http.URL {
	return client.URLs.GammaAim.WithPath(path)
}

// GammaEnvTarget returns a new URL with the given path appended to the Gamma environment root.
func (client *Client) GammaEnvTarget(path string) *http.URL {
	return client.URLs.GammaEnv.WithPath(path)
}

// GammaObservabilityTarget returns a new URL with the given path appended to observability.
func (client *Client) GammaObservabilityTarget(path string) *http.URL {
	return client.URLs.GammaObservability.WithPath(path)
}

// GammaPlatformTarget returns a new URL with the given path appended to the platform module.
func (client *Client) GammaPlatformTarget(path string) *http.URL {
	return client.URLs.GammaPlatform.WithPath(path)
}

// GammaAuthzTarget returns a new URL with the given path appended to Authorization Management.
func (client *Client) GammaAuthzTarget(path string) *http.URL {
	return client.URLs.GammaAuthz.WithPath(path)
}

// NewURLs returns a new URLs instance for the given base URL
// with Org path initialized from the given orgID and Env path initialized from the given envID.
func NewURLs(baseUrl, managementPath, automationPath string, orgID, envID string) (*URLs, error) {
	base, err := http.NewURL(baseUrl)
	if err != nil {
		return nil, err
	}

	root := base.WithPath(managementPath)
	org := root.WithPath(orgPath, orgID)

	envV1 := org.WithPath(envPath, envID)
	envV2 := root.WithPath("v2").WithPath(orgPath, orgID).WithPath(envPath, envID)

	auto := base.WithPath(automationPath).WithPath(orgPath, orgID).WithPath(envPath, envID)
	// Gamma is served on the same host as the management API, beside /management and /automation.
	gammaEnv := base.WithPath("/gamma").WithPath(orgPath, orgID).WithPath(envPath, envID)
	gammaAim := gammaEnv.WithPath("modules", "aim")
	gammaObservability := gammaEnv.WithPath("observability")
	gammaPlatform := gammaEnv.WithPath("modules", "platform")
	gammaAuthz := gammaEnv.WithPath("modules", "authz")

	return &URLs{
		Org:                org,
		EnvV1:              envV1,
		EnvV2:              envV2,
		Automation:         auto,
		GammaAim:           gammaAim,
		GammaEnv:           gammaEnv,
		GammaObservability: gammaObservability,
		GammaPlatform:      gammaPlatform,
		GammaAuthz:         gammaAuthz,
	}, nil
}
