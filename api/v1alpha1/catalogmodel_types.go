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

var _ core.ContextAwareObject = &CatalogModel{}
var _ core.Spec = &CatalogModelSpec{}
var _ core.Status = &CatalogModelStatus{}
var _ core.ConditionAware = &CatalogModel{}

// CatalogModelSpec defines the desired state of a catalog model.
// +kubebuilder:object:generate=true
// +kubebuilder:validation:XValidation:rule="has(self.sourceRef) != has(self.manualSource)",message="set sourceRef or manualSource"
// +kubebuilder:validation:XValidation:rule="self.entityId == oldSelf.entityId",message="entityId is immutable"
type CatalogModelSpec struct {
	// EntityID is the slug of the model. The platform stores it as model.<entityId>, or model.<source>.<entityId>.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^[a-z0-9_-]+$`
	EntityID string `json:"entityId"`
	// SourceRef is the CatalogModelSource this model belongs to.
	// +kubebuilder:validation:Optional
	SourceRef *refs.NamespacedName `json:"sourceRef,omitempty"`
	// ManualSource names the hand-entered source. The operator creates that source when the environment has none.
	// +kubebuilder:validation:Optional
	ManualSource *string `json:"manualSource,omitempty"`
	// Definition is the model as the catalog stores it: name, context window, capabilities, price.
	// +kubebuilder:validation:Required
	Definition *utils.GenericStringMap `json:"definition"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *CatalogModelSpec) Hash() string {
	return hash.Calculate(spec)
}

// CatalogModelStatus defines the observed state of a catalog model.
type CatalogModelStatus struct {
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

func (s *CatalogModelStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogModel:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogModelStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogModel:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogModelStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *CatalogModelStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// CatalogModel is a model in the Gravitee AI catalog. The Automation API has no kind for it, so the operator reconciles it on the Agent Management module.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Entity ID",type=string,JSONPath=`.spec.entityId`
// +kubebuilder:resource:shortName=graviteecatalogmodels
// +kubebuilder:storageversion
type CatalogModel struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              CatalogModelSpec   `json:"spec,omitempty"`
	Status            CatalogModelStatus `json:"status,omitempty"`
}

// CatalogModelList contains a list of CatalogModel resources.
// +kubebuilder:object:root=true
type CatalogModelList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CatalogModel `json:"items"`
}

func (t *CatalogModel) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *CatalogModel) GetSpec() core.Spec {
	return &t.Spec
}

func (t *CatalogModel) GetStatus() core.Status {
	return &t.Status
}

func (t *CatalogModel) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *CatalogModel) GetID() string {
	return t.Status.ID
}

func (t *CatalogModel) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *CatalogModel) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *CatalogModel) GetEnvID() string {
	return t.Status.EnvID
}

func (t *CatalogModel) GetOrgID() string {
	return t.Status.OrgID
}

func (t *CatalogModel) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *CatalogModel) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *CatalogModel) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
