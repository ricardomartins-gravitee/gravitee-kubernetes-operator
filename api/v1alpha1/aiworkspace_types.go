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

var _ core.ContextAwareObject = &AiWorkspace{}
var _ core.Spec = &AiWorkspaceSpec{}
var _ core.Status = &AiWorkspaceStatus{}
var _ core.ConditionAware = &AiWorkspace{}

// AiWorkspaceComponentModel is one model on a workspace endpoint, with the price the workspace charges.
type AiWorkspaceComponentModel struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// +kubebuilder:validation:Optional
	Aliases []string `json:"aliases,omitempty"`
	// InputPrice is dollars per million input tokens.
	// +kubebuilder:validation:Optional
	InputPrice *string `json:"inputPrice,omitempty"`
	// OutputPrice is dollars per million output tokens.
	// +kubebuilder:validation:Optional
	OutputPrice *string `json:"outputPrice,omitempty"`
}

// AiWorkspaceComponent is an endpoint the workspace calls, with the models it serves.
type AiWorkspaceComponent struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// Provider is the wire provider, such as OPEN_AI_COMPATIBLE.
	// +kubebuilder:validation:Required
	Provider string `json:"provider"`
	// Target is the endpoint address.
	// +kubebuilder:validation:Required
	Target string `json:"target"`
	// PrefixPolicy defaults to PREFIXED_BOTH. NO_PREFIX serves the model under the name it is asked.
	// +kubebuilder:validation:Optional
	PrefixPolicy *string `json:"prefixPolicy,omitempty"`
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	Models []AiWorkspaceComponentModel `json:"models"`
}

// AiWorkspaceMember is a platform user placed in one budget of the workspace.
type AiWorkspaceMember struct {
	// Source defaults to gravitee. A user of another source is only found, and skipped when optional.
	// +kubebuilder:validation:Optional
	Source *string `json:"source,omitempty"`
	// +kubebuilder:validation:Required
	SourceID string `json:"sourceId"`
	// +kubebuilder:validation:Optional
	FirstName *string `json:"firstName,omitempty"`
	// +kubebuilder:validation:Optional
	LastName *string `json:"lastName,omitempty"`
	// +kubebuilder:validation:Optional
	Email *string `json:"email,omitempty"`
	// Budget is the budget name in this workspace.
	// +kubebuilder:validation:Required
	Budget string `json:"budget"`
	// Optional skips a user the platform does not know, instead of failing the reconcile.
	// +kubebuilder:validation:Optional
	Optional *bool `json:"optional,omitempty"`
}

// AiWorkspaceBudget is a spend limit. Dollars are stored as millionths of a dollar.
type AiWorkspaceBudget struct {
	// +kubebuilder:validation:Optional
	Name string `json:"name,omitempty"`
	// Dollars is a decimal amount, such as "5" or "2.5".
	// +kubebuilder:validation:Required
	Dollars string `json:"dollars"`
	// Period is the budget window, such as MONTHLY.
	// +kubebuilder:validation:Required
	Period string `json:"period"`
	// +kubebuilder:validation:Optional
	RequestRate *int `json:"requestRate,omitempty"`
}

// AiWorkspaceSpec defines the desired state of an AI workspace.
// +kubebuilder:object:generate=true
type AiWorkspaceSpec struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// Version defaults to 1.0.
	// +kubebuilder:validation:Optional
	Version *string `json:"version,omitempty"`
	// +kubebuilder:validation:Optional
	Description *string `json:"description,omitempty"`
	// +kubebuilder:validation:Optional
	Tags []string `json:"tags,omitempty"`
	// DefaultBudget is the budget the workspace is created with.
	// +kubebuilder:validation:Required
	DefaultBudget AiWorkspaceBudget `json:"defaultBudget"`
	// Budgets are additional budgets, matched by name.
	// +kubebuilder:validation:Optional
	Budgets []AiWorkspaceBudget `json:"budgets,omitempty"`
	// Components are the models the workspace serves, each with its own endpoint.
	// +kubebuilder:validation:Optional
	Components []AiWorkspaceComponent `json:"components,omitempty"`
	// Analytics is what the gateway records for each call.
	// +kubebuilder:validation:Optional
	Analytics *utils.GenericStringMap `json:"analytics,omitempty"`
	// Members are platform users, each placed in a budget of this workspace.
	// +kubebuilder:validation:Optional
	Members []AiWorkspaceMember `json:"members,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *AiWorkspaceSpec) Hash() string {
	return hash.Calculate(spec)
}

// AiWorkspaceStatus defines the observed state of an AI workspace.
type AiWorkspaceStatus struct {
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

func (s *AiWorkspaceStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *AiWorkspace:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AiWorkspaceStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *AiWorkspace:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AiWorkspaceStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *AiWorkspaceStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// AiWorkspace is an AI workspace in Agent Management, with its default budget and any further budgets.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Name",type=string,JSONPath=`.spec.name`
// +kubebuilder:resource:shortName=graviteeaiworkspaces
// +kubebuilder:storageversion
type AiWorkspace struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              AiWorkspaceSpec   `json:"spec,omitempty"`
	Status            AiWorkspaceStatus `json:"status,omitempty"`
}

// AiWorkspaceList contains a list of AiWorkspace resources.
// +kubebuilder:object:root=true
type AiWorkspaceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AiWorkspace `json:"items"`
}

func (t *AiWorkspace) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *AiWorkspace) GetSpec() core.Spec {
	return &t.Spec
}

func (t *AiWorkspace) GetStatus() core.Status {
	return &t.Status
}

func (t *AiWorkspace) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *AiWorkspace) GetID() string {
	return t.Status.ID
}

func (t *AiWorkspace) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *AiWorkspace) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *AiWorkspace) GetEnvID() string {
	return t.Status.EnvID
}

func (t *AiWorkspace) GetOrgID() string {
	return t.Status.OrgID
}

func (t *AiWorkspace) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *AiWorkspace) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *AiWorkspace) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
