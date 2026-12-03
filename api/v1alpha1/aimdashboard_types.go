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

var _ core.ContextAwareObject = &AimDashboard{}
var _ core.Spec = &AimDashboardSpec{}
var _ core.Status = &AimDashboardStatus{}
var _ core.ConditionAware = &AimDashboard{}

// AimDashboardSpec defines the desired state of an AI dashboard.
// +kubebuilder:object:generate=true
// +kubebuilder:validation:XValidation:rule="self.dashboardId == oldSelf.dashboardId",message="dashboardId is immutable"
type AimDashboardSpec struct {
	// DashboardID is the id observability stores the dashboard under.
	// +kubebuilder:validation:Required
	DashboardID string `json:"dashboardId"`
	// +kubebuilder:validation:Required
	Title string `json:"title"`
	// +kubebuilder:validation:Optional
	Description *string `json:"description,omitempty"`
	// Module defaults to aim.
	// +kubebuilder:validation:Optional
	Module *string `json:"module,omitempty"`
	// +kubebuilder:validation:Optional
	Filters *utils.GenericStringMap `json:"filters,omitempty"`
	// +kubebuilder:validation:Optional
	TimeRange *utils.GenericStringMap `json:"timeRange,omitempty"`
	// +kubebuilder:validation:Optional
	Widgets []utils.GenericStringMap `json:"widgets,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *AimDashboardSpec) Hash() string {
	return hash.Calculate(spec)
}

// AimDashboardStatus defines the observed state of an AI dashboard.
type AimDashboardStatus struct {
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

func (s *AimDashboardStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *AimDashboard:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AimDashboardStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *AimDashboard:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AimDashboardStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *AimDashboardStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// AimDashboard is a dashboard in Agent Management observability.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Title",type=string,JSONPath=`.spec.title`
// +kubebuilder:resource:shortName=graviteeaimdashboards
// +kubebuilder:storageversion
type AimDashboard struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              AimDashboardSpec   `json:"spec,omitempty"`
	Status            AimDashboardStatus `json:"status,omitempty"`
}

// AimDashboardList contains a list of AimDashboard resources.
// +kubebuilder:object:root=true
type AimDashboardList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AimDashboard `json:"items"`
}

func (t *AimDashboard) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *AimDashboard) GetSpec() core.Spec {
	return &t.Spec
}

func (t *AimDashboard) GetStatus() core.Status {
	return &t.Status
}

func (t *AimDashboard) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *AimDashboard) GetID() string {
	return t.Status.ID
}

func (t *AimDashboard) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *AimDashboard) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *AimDashboard) GetEnvID() string {
	return t.Status.EnvID
}

func (t *AimDashboard) GetOrgID() string {
	return t.Status.OrgID
}

func (t *AimDashboard) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *AimDashboard) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *AimDashboard) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
