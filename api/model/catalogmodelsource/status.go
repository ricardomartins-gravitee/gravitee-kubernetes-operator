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

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type Status struct {
	// The id of the model source in Agent Management. A later update and the delete address it by this id.
	// +kubebuilder:validation:Optional
	ID string `json:"id,omitempty"`
	// The organization id of the management context.
	// +kubebuilder:validation:Optional
	OrgID string `json:"organizationId,omitempty"`
	// The environment id of the management context.
	// +kubebuilder:validation:Optional
	EnvID string `json:"environmentId,omitempty"`
	// sourceKind the platform stored, llm.provider.<kind>.
	// +kubebuilder:validation:Optional
	SourceKind string `json:"sourceKind,omitempty"`
	// Conditions describe the current conditions of the CatalogModelSource.
	//
	// Known condition types are:
	// * "Accepted"
	// * "ResolvedRefs"
	//
	// +optional
	// +listType=map
	// +listMapKey=type
	// +kubebuilder:validation:MaxItems=8
	// +kubebuilder:default={}
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}
