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

var _ core.ContextAwareObject = &CatalogSkill{}
var _ core.Spec = &CatalogSkillSpec{}
var _ core.Status = &CatalogSkillStatus{}
var _ core.ConditionAware = &CatalogSkill{}

// CatalogSkillSpec defines the desired state of a catalog skill.
// +kubebuilder:object:generate=true
type CatalogSkillSpec struct {
	// Name is the skill name SKILL.md declares.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^[a-z0-9_-]+$`
	Name string `json:"name"`
	// Files are the skill folder, keyed by path. SKILL.md is required.
	// +kubebuilder:validation:Required
	Files map[string]string `json:"files"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *CatalogSkillSpec) Hash() string {
	return hash.Calculate(spec)
}

// CatalogSkillStatus defines the observed state of a catalog skill.
type CatalogSkillStatus struct {
	// The id on the platform. A later update and the delete address it by this id.
	// +kubebuilder:validation:Optional
	ID string `json:"id,omitempty"`
	// +kubebuilder:validation:Optional
	OrgID string `json:"organizationId,omitempty"`
	// +kubebuilder:validation:Optional
	EnvID string `json:"environmentId,omitempty"`
	// Digest is the hash of the files last uploaded.
	// +kubebuilder:validation:Optional
	Digest string `json:"digest,omitempty"`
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

func (s *CatalogSkillStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogSkill:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogSkillStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogSkill:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogSkillStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *CatalogSkillStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// CatalogSkill is a skill uploaded to the Agent Management catalog as a zip of its files. A change deletes the skill and uploads it again.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Name",type=string,JSONPath=`.spec.name`
// +kubebuilder:resource:shortName=graviteecatalogskills
// +kubebuilder:storageversion
type CatalogSkill struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              CatalogSkillSpec   `json:"spec,omitempty"`
	Status            CatalogSkillStatus `json:"status,omitempty"`
}

// CatalogSkillList contains a list of CatalogSkill resources.
// +kubebuilder:object:root=true
type CatalogSkillList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CatalogSkill `json:"items"`
}

func (t *CatalogSkill) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *CatalogSkill) GetSpec() core.Spec {
	return &t.Spec
}

func (t *CatalogSkill) GetStatus() core.Status {
	return &t.Status
}

func (t *CatalogSkill) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *CatalogSkill) GetID() string {
	return t.Status.ID
}

func (t *CatalogSkill) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *CatalogSkill) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *CatalogSkill) GetEnvID() string {
	return t.Status.EnvID
}

func (t *CatalogSkill) GetOrgID() string {
	return t.Status.OrgID
}

func (t *CatalogSkill) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *CatalogSkill) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *CatalogSkill) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
