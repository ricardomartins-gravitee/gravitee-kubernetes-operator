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

var _ core.Object = &AMDomainUser{}
var _ core.AMDomainSubResource = &AMDomainUser{}
var _ core.Spec = &AMDomainUserSpec{}
var _ core.Status = &AMDomainUserStatus{}
var _ core.ConditionAware = &AMDomainUser{}

// AMDomainUserSpec defines the desired state of an AM domain user.
// +kubebuilder:object:generate=true
// +kubebuilder:validation:XValidation:rule="self.username == oldSelf.username",message="username is immutable"
// +kubebuilder:validation:XValidation:rule="self.domainRef == oldSelf.domainRef",message="domainRef is immutable"
type AMDomainUserSpec struct {
	// +kubebuilder:validation:Required
	DomainRef refs.NamespacedName `json:"domainRef"`
	// +kubebuilder:validation:Required
	Username string `json:"username"`
	// +kubebuilder:validation:Required
	Email string `json:"email"`
	// +kubebuilder:validation:Required
	FirstName string `json:"firstName"`
	// +kubebuilder:validation:Required
	LastName string `json:"lastName"`
	// Password is applied when the user is created. A later change does not reset it.
	// +kubebuilder:validation:Optional
	Password string `json:"password,omitempty"`
	// AdditionalInformation is merged into the profile AM already holds.
	// +kubebuilder:validation:Optional
	AdditionalInformation *utils.GenericStringMap `json:"additionalInformation,omitempty"`
}

func (spec *AMDomainUserSpec) Hash() string {
	return hash.Calculate(spec)
}

// AMDomainUserStatus defines the observed state of an AM domain user.
type AMDomainUserStatus struct {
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

func (s *AMDomainUserStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *AMDomainUser:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AMDomainUserStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *AMDomainUser:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AMDomainUserStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *AMDomainUserStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// AMDomainUser is a user of an Access Management security domain. The password is sent only when the user is created.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Username",type=string,JSONPath=`.spec.username`
// +kubebuilder:resource:shortName=graviteeamdomainusers
// +kubebuilder:storageversion
type AMDomainUser struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              AMDomainUserSpec   `json:"spec,omitempty"`
	Status            AMDomainUserStatus `json:"status,omitempty"`
}

// AMDomainUserList contains a list of AMDomainUser resources.
// +kubebuilder:object:root=true
type AMDomainUserList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AMDomainUser `json:"items"`
}

func (t *AMDomainUser) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *AMDomainUser) GetSpec() core.Spec {
	return &t.Spec
}

func (t *AMDomainUser) GetStatus() core.Status {
	return &t.Status
}

func (t *AMDomainUser) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *AMDomainUser) GetID() string {
	return t.Status.ID
}

func (t *AMDomainUser) GetDomainRef() core.ObjectRef {
	return &t.Spec.DomainRef
}

func (t *AMDomainUser) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *AMDomainUser) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
