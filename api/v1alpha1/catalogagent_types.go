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

var _ core.ContextAwareObject = &CatalogAgent{}
var _ core.Spec = &CatalogAgentSpec{}
var _ core.Status = &CatalogAgentStatus{}
var _ core.ConditionAware = &CatalogAgent{}

// CatalogAgentAccess is one plan the agent's application may call.
type CatalogAgentAccess struct {
	// +kubebuilder:validation:Required
	APIRef refs.NamespacedName `json:"apiRef"`
	// Plan is the published plan name, such as AI Agent.
	// +kubebuilder:validation:Required
	Plan string `json:"plan"`
	// Paused is the kill switch. Set, the subscription is paused or resumed to match.
	// Omitted, a subscription that already exists is left as it is.
	// +kubebuilder:validation:Optional
	Paused *bool `json:"paused,omitempty"`
}

// CatalogAgentIdentity is how the agent signs in.
type CatalogAgentIdentity struct {
	// IdentityID is the AM application id. Set this, or clientId with domainRef, or providerId with clientId.
	// +kubebuilder:validation:Optional
	IdentityID *string `json:"identityId,omitempty"`
	// +kubebuilder:validation:Optional
	ClientID *string `json:"clientId,omitempty"`
	// DomainRef is the AM security domain the client id is looked up in.
	// +kubebuilder:validation:Optional
	DomainRef *refs.NamespacedName `json:"domainRef,omitempty"`
	// ProviderID associates an Agent Identity Provider client instead of an AM application.
	// +kubebuilder:validation:Optional
	ProviderID *string `json:"providerId,omitempty"`
}

// CatalogAgentSpec defines the desired state of a catalog agent.
// +kubebuilder:object:generate=true
// +kubebuilder:validation:XValidation:rule="has(self.sourceRef) != has(self.manualSource)",message="set sourceRef or manualSource"
// +kubebuilder:validation:XValidation:rule="self.entityId == oldSelf.entityId",message="entityId is immutable"
type CatalogAgentSpec struct {
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^[a-z0-9_-]+$`
	EntityID string `json:"entityId"`
	// Definition is the agent card written by hand. It needs a name.
	// +kubebuilder:validation:Required
	Definition *utils.GenericStringMap `json:"definition"`
	// Origin defaults to CUSTOM.
	// +kubebuilder:validation:Optional
	Origin *string `json:"origin,omitempty"`
	// RiskClassification is negligible, limited, moderate or high.
	// +kubebuilder:validation:Optional
	RiskClassification *string `json:"riskClassification,omitempty"`
	// +kubebuilder:validation:Optional
	Metadata *utils.GenericStringMap `json:"metadata,omitempty"`
	// +kubebuilder:validation:Optional
	SourceRef *refs.NamespacedName `json:"sourceRef,omitempty"`
	// +kubebuilder:validation:Optional
	ManualSource *string `json:"manualSource,omitempty"`
	// Identity links the agent to an Access Management application, or to a provider client.
	// +kubebuilder:validation:Optional
	Identity *CatalogAgentIdentity `json:"identity,omitempty"`
	// FromCard asks Agent Management to parse definition as an agent card before it is stored.
	// +kubebuilder:validation:Optional
	FromCard *bool `json:"fromCard,omitempty"`
	// Access subscribes the application Agent Management makes for the agent to each API plan.
	// +kubebuilder:validation:Optional
	Access []CatalogAgentAccess `json:"access,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *CatalogAgentSpec) Hash() string {
	return hash.Calculate(spec)
}

// CatalogAgentStatus defines the observed state of a catalog agent.
type CatalogAgentStatus struct {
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

func (s *CatalogAgentStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogAgent:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogAgentStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogAgent:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogAgentStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *CatalogAgentStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// CatalogAgent is an agent in the Agent Management catalog, with an optional link to an Access Management application.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Entity ID",type=string,JSONPath=`.spec.entityId`
// +kubebuilder:resource:shortName=graviteecatalogagents
// +kubebuilder:storageversion
type CatalogAgent struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              CatalogAgentSpec   `json:"spec,omitempty"`
	Status            CatalogAgentStatus `json:"status,omitempty"`
}

// CatalogAgentList contains a list of CatalogAgent resources.
// +kubebuilder:object:root=true
type CatalogAgentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CatalogAgent `json:"items"`
}

func (t *CatalogAgent) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *CatalogAgent) GetSpec() core.Spec {
	return &t.Spec
}

func (t *CatalogAgent) GetStatus() core.Status {
	return &t.Status
}

func (t *CatalogAgent) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *CatalogAgent) GetID() string {
	return t.Status.ID
}

func (t *CatalogAgent) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *CatalogAgent) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *CatalogAgent) GetEnvID() string {
	return t.Status.EnvID
}

func (t *CatalogAgent) GetOrgID() string {
	return t.Status.OrgID
}

func (t *CatalogAgent) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *CatalogAgent) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *CatalogAgent) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
