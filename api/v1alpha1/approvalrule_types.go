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

var _ core.ContextAwareObject = &ApprovalRule{}
var _ core.Spec = &ApprovalRuleSpec{}
var _ core.Status = &ApprovalRuleStatus{}
var _ core.ConditionAware = &ApprovalRule{}

// ApprovalRuleSpec defines the desired state of an approval rule.
// +kubebuilder:object:generate=true
type ApprovalRuleSpec struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// +kubebuilder:validation:Optional
	Enabled *bool `json:"enabled,omitempty"`
	// Rule is the rest of the rule. Versions differ on ttlSeconds and timeToDecideSeconds, so those keys are sent as written.
	// +kubebuilder:validation:Optional
	Rule *utils.GenericStringMap `json:"rule,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *ApprovalRuleSpec) Hash() string {
	return hash.Calculate(spec)
}

// ApprovalRuleStatus defines the observed state of an approval rule.
type ApprovalRuleStatus struct {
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

func (s *ApprovalRuleStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *ApprovalRule:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *ApprovalRuleStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *ApprovalRule:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *ApprovalRuleStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *ApprovalRuleStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// ApprovalRule is an approval rule in Agent Management. Fields that differ by platform version are sent as written in rule.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Name",type=string,JSONPath=`.spec.name`
// +kubebuilder:resource:shortName=graviteeapprovalrules
// +kubebuilder:storageversion
type ApprovalRule struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ApprovalRuleSpec   `json:"spec,omitempty"`
	Status            ApprovalRuleStatus `json:"status,omitempty"`
}

// ApprovalRuleList contains a list of ApprovalRule resources.
// +kubebuilder:object:root=true
type ApprovalRuleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ApprovalRule `json:"items"`
}

func (t *ApprovalRule) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *ApprovalRule) GetSpec() core.Spec {
	return &t.Spec
}

func (t *ApprovalRule) GetStatus() core.Status {
	return &t.Status
}

func (t *ApprovalRule) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *ApprovalRule) GetID() string {
	return t.Status.ID
}

func (t *ApprovalRule) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *ApprovalRule) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *ApprovalRule) GetEnvID() string {
	return t.Status.EnvID
}

func (t *ApprovalRule) GetOrgID() string {
	return t.Status.OrgID
}

func (t *ApprovalRule) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *ApprovalRule) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *ApprovalRule) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
