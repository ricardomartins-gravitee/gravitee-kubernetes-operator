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

var _ core.ContextAwareObject = &CatalogCredential{}
var _ core.Spec = &CatalogCredentialSpec{}
var _ core.Status = &CatalogCredentialStatus{}
var _ core.ConditionAware = &CatalogCredential{}

// CatalogCredentialSpec defines the desired state of a catalog credential.
// +kubebuilder:object:generate=true
type CatalogCredentialSpec struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// Credentials holds the secret. type is api-key, bearer or service-account, and the secret fields sit beside it.
	// +kubebuilder:validation:Required
	Credentials *utils.GenericStringMap `json:"credentials"`
	// Service is an optional service id the credential is bound to.
	// +kubebuilder:validation:Optional
	Service *string `json:"service,omitempty"`
	// AllowedUsageSurfaces limits where the credential may be used. Empty sends the platform default.
	// +kubebuilder:validation:Optional
	AllowedUsageSurfaces []string `json:"allowedUsageSurfaces,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *CatalogCredentialSpec) Hash() string {
	return hash.Calculate(spec)
}

// CatalogCredentialStatus defines the observed state of a catalog credential.
type CatalogCredentialStatus struct {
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

func (s *CatalogCredentialStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogCredential:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogCredentialStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *CatalogCredential:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *CatalogCredentialStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *CatalogCredentialStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// CatalogCredential is a credential in the Agent Management vault. The secret is written and never read back.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Name",type=string,JSONPath=`.spec.name`
// +kubebuilder:resource:shortName=graviteecatalogcredentials
// +kubebuilder:storageversion
type CatalogCredential struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              CatalogCredentialSpec   `json:"spec,omitempty"`
	Status            CatalogCredentialStatus `json:"status,omitempty"`
}

// CatalogCredentialList contains a list of CatalogCredential resources.
// +kubebuilder:object:root=true
type CatalogCredentialList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CatalogCredential `json:"items"`
}

func (t *CatalogCredential) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *CatalogCredential) GetSpec() core.Spec {
	return &t.Spec
}

func (t *CatalogCredential) GetStatus() core.Status {
	return &t.Status
}

func (t *CatalogCredential) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *CatalogCredential) GetID() string {
	return t.Status.ID
}

func (t *CatalogCredential) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *CatalogCredential) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *CatalogCredential) GetEnvID() string {
	return t.Status.EnvID
}

func (t *CatalogCredential) GetOrgID() string {
	return t.Status.OrgID
}

func (t *CatalogCredential) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *CatalogCredential) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *CatalogCredential) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
