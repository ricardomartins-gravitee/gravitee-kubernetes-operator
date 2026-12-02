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

package catalogmodelsource

// Format is how a model source speaks to the service that serves its models.
// +kubebuilder:validation:Enum=OPEN_AI;OPEN_AI_COMPATIBLE;GEMINI;ANTHROPIC;BEDROCK;VERTEX_AI
type Format string

const (
	FormatOpenAI           Format = "OPEN_AI"
	FormatOpenAICompatible Format = "OPEN_AI_COMPATIBLE"
	FormatGemini           Format = "GEMINI"
	FormatAnthropic        Format = "ANTHROPIC"
	FormatBedrock          Format = "BEDROCK"
	FormatVertexAI         Format = "VERTEX_AI"
)

// AuthType is how calls to the model source are authenticated.
// +kubebuilder:validation:Enum=NONE;API_KEY;BEARER;SERVICE_ACCOUNT
type AuthType string

const (
	AuthTypeNone           AuthType = "NONE"
	AuthTypeAPIKey         AuthType = "API_KEY"
	AuthTypeBearer         AuthType = "BEARER"
	AuthTypeServiceAccount AuthType = "SERVICE_ACCOUNT"
)

// Auth is the authentication a model source declares. The key itself is not stored here:
// a provider or an LLM proxy that uses the source carries the secret.
// +kubebuilder:validation:XValidation:rule="self.type != 'API_KEY' || has(self.headerName)",message="headerName must be set when type is API_KEY"
// +kubebuilder:validation:XValidation:rule="self.type == 'API_KEY' || !has(self.headerName)",message="headerName must not be set when type is not API_KEY"
type Auth struct {
	// +kubebuilder:validation:Required
	Type AuthType `json:"type"`
	// Header that carries the key. Required when type is API_KEY, and only then.
	// +kubebuilder:validation:Optional
	HeaderName *string `json:"headerName,omitempty"`
}

// Type defines a model source: where a family of models is served, and how it is reached.
// Agent Management keeps one source of each kind in an environment.
type Type struct {
	// What the console shows for the source.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	Name string `json:"name"`
	// Provider kind, such as anthropic or openai. Lower case letters, digits, dashes and
	// underscores. Immutable: the platform addresses the source by llm.provider.<kind>.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^[a-z0-9_-]+$`
	// +kubebuilder:validation:MaxLength=64
	Kind string `json:"kind"`
	// Base URL of the service that serves the models.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Format=uri
	BaseURL string `json:"baseUrl"`
	// Wire format of that service.
	// +kubebuilder:validation:Required
	Format Format `json:"format"`
	// +kubebuilder:validation:Required
	Auth Auth `json:"auth"`
}
