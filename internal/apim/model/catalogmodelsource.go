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

package model

import "github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"

const modelSourceKindPrefix = "llm.provider."

// CatalogModelSourceBody is the Agent Management payload of a model source
// (POST or PUT /catalog/sources). The platform keeps one source of each sourceKind.
type CatalogModelSourceBody struct {
	SourceKind string                       `json:"sourceKind"`
	Definition CatalogModelSourceDefinition `json:"definition"`
}

// CatalogModelSourceDefinition is the definition a model source stores.
type CatalogModelSourceDefinition struct {
	Type       string                 `json:"type"`
	Name       string                 `json:"name"`
	BaseURL    string                 `json:"baseUrl"`
	Format     string                 `json:"format"`
	AuthMethod CatalogModelSourceAuth `json:"authMethod"`
}

// CatalogModelSourceAuth is the auth method a model source declares. A secret is not part of it.
type CatalogModelSourceAuth struct {
	Type       string  `json:"type"`
	HeaderName *string `json:"headerName,omitempty"`
}

// CatalogModelSourceState is a model source as Agent Management returns it.
type CatalogModelSourceState struct {
	ID         string                       `json:"id"`
	SourceKind string                       `json:"sourceKind"`
	Definition CatalogModelSourceDefinition `json:"definition"`
}

// ToCatalogModelSourceBody builds the payload of a CatalogModelSource.
// sourceKind is llm.provider.<kind>, which is how the platform names the source.
func ToCatalogModelSourceBody(src *v1alpha1.CatalogModelSource) CatalogModelSourceBody {
	auth := CatalogModelSourceAuth{Type: string(src.Spec.Auth.Type)}
	if src.Spec.Auth.Type == "API_KEY" {
		auth.HeaderName = src.Spec.Auth.HeaderName
	}
	return CatalogModelSourceBody{
		SourceKind: modelSourceKindPrefix + src.Spec.Kind,
		Definition: CatalogModelSourceDefinition{
			Type:       "llm-provider",
			Name:       src.Spec.Name,
			BaseURL:    src.Spec.BaseURL,
			Format:     string(src.Spec.Format),
			AuthMethod: auth,
		},
	}
}

// SameDefinition reports whether the platform holds the definition the body would write.
// Header names are compared by value: the two sides do not share the pointer.
func (s CatalogModelSourceState) SameDefinition(body CatalogModelSourceBody) bool {
	if s.SourceKind != body.SourceKind {
		return false
	}
	got, want := s.Definition, body.Definition
	return got.Type == want.Type && got.Name == want.Name && got.BaseURL == want.BaseURL &&
		got.Format == want.Format && got.AuthMethod.Type == want.AuthMethod.Type &&
		textOf(got.AuthMethod.HeaderName) == textOf(want.AuthMethod.HeaderName)
}

func textOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
