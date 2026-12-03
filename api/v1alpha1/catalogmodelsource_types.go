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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/catalogmodelsource"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var _ core.ContextAwareObject = &CatalogModelSource{}
var _ core.Spec = &CatalogModelSourceSpec{}
var _ core.Status = &CatalogModelSourceStatus{}
var _ core.ConditionAware = &CatalogModelSource{}

// CatalogModelSourceSpec defines the desired state of a CatalogModelSource.
// +kubebuilder:object:generate=true
// +kubebuilder:validation:XValidation:rule="self.kind == oldSelf.kind",message="kind is immutable"
type CatalogModelSourceSpec struct {
	catalogmodelsource.Type `json:",inline"`
	// Reference to a ManagementContext that determines which APIM instance this source is registered in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *CatalogModelSourceSpec) Hash() string {
	return hash.Calculate(spec)
}

// CatalogModelSourceStatus defines the observed state of a CatalogModelSource.
type CatalogModelSourceStatus struct {
	catalogmodelsource.Status `json:",inline"`
}

func (s *CatalogModelSourceStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogModelSource:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogModelSourceStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogModelSource:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogModelSourceStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *CatalogModelSourceStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// CatalogModelSource is a model source in the Gravitee AI catalog: where a family of models
// is served. The Automation API has no kind for it, so the operator reconciles it on the
// Agent Management module.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Kind",type=string,JSONPath=`.spec.kind`
// +kubebuilder:printcolumn:name="Format",type=string,JSONPath=`.spec.format`
// +kubebuilder:printcolumn:name="Source",type=string,JSONPath=`.status.sourceKind`
// +kubebuilder:resource:shortName=graviteecatalogmodelsources
// +kubebuilder:storageversion
type CatalogModelSource struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              CatalogModelSourceSpec   `json:"spec,omitempty"`
	Status            CatalogModelSourceStatus `json:"status,omitempty"`
}

// CatalogModelSourceList contains a list of CatalogModelSource resources.
// +kubebuilder:object:root=true
type CatalogModelSourceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CatalogModelSource `json:"items"`
}

func (t *CatalogModelSource) GetRef() core.ObjectRef {
	return &refs.NamespacedName{
		Name:      t.Name,
		Namespace: t.Namespace,
	}
}

func (t *CatalogModelSource) GetSpec() core.Spec {
	return &t.Spec
}

func (t *CatalogModelSource) GetStatus() core.Status {
	return &t.Status
}

func (t *CatalogModelSource) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *CatalogModelSource) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *CatalogModelSource) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *CatalogModelSource) GetEnvID() string {
	return t.Status.EnvID
}

func (t *CatalogModelSource) GetID() string {
	return t.Status.ID
}

func (t *CatalogModelSource) GetOrgID() string {
	return t.Status.OrgID
}

func (t *CatalogModelSource) PopulateIDs(_ core.ContextModel, _ bool) {
	// done when calling the API
}

func (t *CatalogModelSource) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *CatalogModelSource) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
