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

var _ core.ContextAwareObject = &AimAccessLink{}
var _ core.Spec = &AimAccessLinkSpec{}
var _ core.Status = &AimAccessLinkStatus{}
var _ core.ConditionAware = &AimAccessLink{}

// AimAccessLinkSpec defines the desired state of an AM access link.
// +kubebuilder:object:generate=true
type AimAccessLinkSpec struct {
	// DomainRef is the AM security domain Agent Identity lists.
	// +kubebuilder:validation:Required
	DomainRef refs.NamespacedName `json:"domainRef"`
	// BaseURL is AM's management API as API Management reaches it.
	// +kubebuilder:validation:Required
	BaseURL string `json:"baseUrl"`
	// GatewayURL is AM's gateway as a browser reaches it.
	// +kubebuilder:validation:Required
	GatewayURL string `json:"gatewayUrl"`
	// TokenSecretRef holds bearerToken, sent only when Gamma has no AM token yet.
	// +kubebuilder:validation:Optional
	TokenSecretRef *refs.NamespacedName `json:"tokenSecretRef,omitempty"`
	// ServiceAccount is an Access Management organization service account. When Gamma has no
	// token and tokenSecretRef is empty, the operator creates this account, gives it the
	// organization owner role, and sends a new token. The account is not deleted with the link.
	// +kubebuilder:validation:Optional
	ServiceAccount *string `json:"serviceAccount,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *AimAccessLinkSpec) Hash() string {
	return hash.Calculate(spec)
}

// AimAccessLinkStatus defines the observed state of an AM access link.
type AimAccessLinkStatus struct {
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

func (s *AimAccessLinkStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *AimAccessLink:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AimAccessLinkStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *AimAccessLink:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AimAccessLinkStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *AimAccessLinkStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// AimAccessLink is the link from Agent Management to one Access Management domain. Deleting the resource leaves the link in place: Gamma has no API that removes it.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Domain",type=string,JSONPath=`.spec.domainRef.name`
// +kubebuilder:resource:shortName=graviteeaimaccesslinks
// +kubebuilder:storageversion
type AimAccessLink struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              AimAccessLinkSpec   `json:"spec,omitempty"`
	Status            AimAccessLinkStatus `json:"status,omitempty"`
}

// AimAccessLinkList contains a list of AimAccessLink resources.
// +kubebuilder:object:root=true
type AimAccessLinkList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AimAccessLink `json:"items"`
}

func (t *AimAccessLink) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *AimAccessLink) GetSpec() core.Spec {
	return &t.Spec
}

func (t *AimAccessLink) GetStatus() core.Status {
	return &t.Status
}

func (t *AimAccessLink) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *AimAccessLink) GetID() string {
	return t.Status.ID
}

func (t *AimAccessLink) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *AimAccessLink) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *AimAccessLink) GetEnvID() string {
	return t.Status.EnvID
}

func (t *AimAccessLink) GetOrgID() string {
	return t.Status.OrgID
}

func (t *AimAccessLink) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *AimAccessLink) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *AimAccessLink) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
