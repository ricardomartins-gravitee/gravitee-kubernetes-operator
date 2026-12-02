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

package v1alpha1

import (
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var _ core.Object = &AMProtectedResource{}
var _ core.AMDomainSubResource = &AMProtectedResource{}
var _ core.Spec = &AMProtectedResourceSpec{}
var _ core.Status = &AMProtectedResourceStatus{}
var _ core.ConditionAware = &AMProtectedResource{}

// AMProtectedResourceTool is one tool of a protected MCP server.
type AMProtectedResourceTool struct {
	// +kubebuilder:validation:Required
	Key string `json:"key"`
	// +kubebuilder:validation:Optional
	Description *string `json:"description,omitempty"`
	// Type defaults to MCP_TOOL.
	// +kubebuilder:validation:Optional
	Type *string `json:"type,omitempty"`
	// +kubebuilder:validation:Optional
	Scopes []string `json:"scopes,omitempty"`
}

// AMProtectedResourceSpec defines the desired state of an AM protected resource.
// +kubebuilder:object:generate=true
// +kubebuilder:validation:XValidation:rule="self.clientId == oldSelf.clientId",message="clientId is immutable"
// +kubebuilder:validation:XValidation:rule="self.domainRef == oldSelf.domainRef",message="domainRef is immutable"
type AMProtectedResourceSpec struct {
	// +kubebuilder:validation:Required
	DomainRef refs.NamespacedName `json:"domainRef"`
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// +kubebuilder:validation:Optional
	Description *string `json:"description,omitempty"`
	// Type defaults to MCP_SERVER.
	// +kubebuilder:validation:Optional
	Type *string `json:"type,omitempty"`
	// +kubebuilder:validation:Optional
	ResourceIdentifiers []string `json:"resourceIdentifiers,omitempty"`
	// +kubebuilder:validation:Required
	ClientID string `json:"clientId"`
	// ClientSecret is sent to AM and not kept in status.
	// +kubebuilder:validation:Optional
	ClientSecret string `json:"clientSecret,omitempty"`
	// +kubebuilder:validation:Optional
	Tools []AMProtectedResourceTool `json:"tools,omitempty"`
}

func (spec *AMProtectedResourceSpec) Hash() string {
	return hash.Calculate(spec)
}

// AMProtectedResourceStatus defines the observed state of an AM protected resource.
type AMProtectedResourceStatus struct {
	// The id on the platform. A later update and the delete address it by this id.
	// +kubebuilder:validation:Optional
	ID string `json:"id,omitempty"`
	// +kubebuilder:validation:Optional
	OrgID string `json:"organizationId,omitempty"`
	// +kubebuilder:validation:Optional
	EnvID string `json:"environmentId,omitempty"`
	// Conditions describe the current conditions of the resource.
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

func (s *AMProtectedResourceStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *AMProtectedResource:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AMProtectedResourceStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *AMProtectedResource:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AMProtectedResourceStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *AMProtectedResourceStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// AMProtectedResource is a protected resource of an Access Management security domain, found by its client id. The client secret is written and not stored in status.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Client",type=string,JSONPath=`.spec.clientId`
// +kubebuilder:resource:shortName=graviteeamprotectedresources
// +kubebuilder:storageversion
type AMProtectedResource struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              AMProtectedResourceSpec   `json:"spec,omitempty"`
	Status            AMProtectedResourceStatus `json:"status,omitempty"`
}

// AMProtectedResourceList contains a list of AMProtectedResource resources.
// +kubebuilder:object:root=true
type AMProtectedResourceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AMProtectedResource `json:"items"`
}

func (t *AMProtectedResource) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *AMProtectedResource) GetSpec() core.Spec {
	return &t.Spec
}

func (t *AMProtectedResource) GetStatus() core.Status {
	return &t.Status
}

func (t *AMProtectedResource) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *AMProtectedResource) GetID() string {
	return t.Status.ID
}

func (t *AMProtectedResource) GetDomainRef() core.ObjectRef {
	return &t.Spec.DomainRef
}

func (t *AMProtectedResource) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *AMProtectedResource) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
