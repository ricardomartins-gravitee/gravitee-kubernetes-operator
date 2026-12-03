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

var _ core.ContextAwareObject = &CatalogKnowledge{}
var _ core.Spec = &CatalogKnowledgeSpec{}
var _ core.Status = &CatalogKnowledgeStatus{}
var _ core.ConditionAware = &CatalogKnowledge{}

// CatalogKnowledgeSpec defines the desired state of a knowledge document.
// +kubebuilder:object:generate=true
// +kubebuilder:validation:XValidation:rule="has(self.sourceRef) != has(self.manualSource)",message="set sourceRef or manualSource"
// +kubebuilder:validation:XValidation:rule="self.entityId == oldSelf.entityId",message="entityId is immutable"
type CatalogKnowledgeSpec struct {
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^[a-z0-9_-]+$`
	EntityID string `json:"entityId"`
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// +kubebuilder:validation:Optional
	Description *string `json:"description,omitempty"`
	// +kubebuilder:validation:Required
	Content string `json:"content"`
	// +kubebuilder:validation:Optional
	SourceRef *refs.NamespacedName `json:"sourceRef,omitempty"`
	// +kubebuilder:validation:Optional
	ManualSource *string `json:"manualSource,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *CatalogKnowledgeSpec) Hash() string {
	return hash.Calculate(spec)
}

// CatalogKnowledgeStatus defines the observed state of a knowledge document.
type CatalogKnowledgeStatus struct {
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

func (s *CatalogKnowledgeStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogKnowledge:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogKnowledgeStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogKnowledge:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogKnowledgeStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *CatalogKnowledgeStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// CatalogKnowledge is an inline knowledge document in the Agent Management catalog.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Entity ID",type=string,JSONPath=`.spec.entityId`
// +kubebuilder:resource:shortName=graviteecatalogknowledges
// +kubebuilder:storageversion
type CatalogKnowledge struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              CatalogKnowledgeSpec   `json:"spec,omitempty"`
	Status            CatalogKnowledgeStatus `json:"status,omitempty"`
}

// CatalogKnowledgeList contains a list of CatalogKnowledge resources.
// +kubebuilder:object:root=true
type CatalogKnowledgeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CatalogKnowledge `json:"items"`
}

func (t *CatalogKnowledge) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *CatalogKnowledge) GetSpec() core.Spec {
	return &t.Spec
}

func (t *CatalogKnowledge) GetStatus() core.Status {
	return &t.Status
}

func (t *CatalogKnowledge) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *CatalogKnowledge) GetID() string {
	return t.Status.ID
}

func (t *CatalogKnowledge) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *CatalogKnowledge) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *CatalogKnowledge) GetEnvID() string {
	return t.Status.EnvID
}

func (t *CatalogKnowledge) GetOrgID() string {
	return t.Status.OrgID
}

func (t *CatalogKnowledge) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *CatalogKnowledge) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *CatalogKnowledge) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
