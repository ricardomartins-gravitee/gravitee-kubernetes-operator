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

var _ core.ContextAwareObject = &AimProvider{}
var _ core.Spec = &AimProviderSpec{}
var _ core.Status = &AimProviderStatus{}
var _ core.ConditionAware = &AimProvider{}

// AimProviderModel is a model the provider declares.
type AimProviderModel struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// +kubebuilder:validation:Optional
	TaskType *string `json:"taskType,omitempty"`
	// +kubebuilder:validation:Optional
	Summary *string `json:"summary,omitempty"`
	// +kubebuilder:validation:Optional
	PricingOverride *utils.GenericStringMap `json:"pricingOverride,omitempty"`
	// SourceModelID is the id the provider serves the model under, when it differs from the name.
	// +kubebuilder:validation:Optional
	SourceModelID *string `json:"sourceModelId,omitempty"`
	// RegistryRef points at a model in a provider template, such as templateId and modelId.
	// +kubebuilder:validation:Optional
	RegistryRef *utils.GenericStringMap `json:"registryRef,omitempty"`
}

// AimProviderSpec defines the desired state of an AI provider.
// +kubebuilder:object:generate=true
// +kubebuilder:validation:XValidation:rule="self.slug == oldSelf.slug",message="slug is immutable"
type AimProviderSpec struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^[a-z0-9_-]+$`
	Slug string `json:"slug"`
	// Visibility defaults to RESTRICTED.
	// +kubebuilder:validation:Optional
	Visibility *string `json:"visibility,omitempty"`
	// Connection is how the provider is reached, including type and targetUri.
	// +kubebuilder:validation:Required
	Connection *utils.GenericStringMap `json:"connection"`
	// CredentialRef is the CatalogCredential the provider authenticates with.
	// +kubebuilder:validation:Optional
	CredentialRef *refs.NamespacedName `json:"credentialRef,omitempty"`
	// +kubebuilder:validation:Optional
	Models []AimProviderModel `json:"models,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *AimProviderSpec) Hash() string {
	return hash.Calculate(spec)
}

// AimProviderStatus defines the observed state of an AI provider.
type AimProviderStatus struct {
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

func (s *AimProviderStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *AimProvider:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AimProviderStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *AimProvider:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *AimProviderStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *AimProviderStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// AimProvider is an AI provider in the Agent Management catalog, with the models it declares.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Slug",type=string,JSONPath=`.spec.slug`
// +kubebuilder:resource:shortName=graviteeaimproviders
// +kubebuilder:storageversion
type AimProvider struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              AimProviderSpec   `json:"spec,omitempty"`
	Status            AimProviderStatus `json:"status,omitempty"`
}

// AimProviderList contains a list of AimProvider resources.
// +kubebuilder:object:root=true
type AimProviderList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AimProvider `json:"items"`
}

func (t *AimProvider) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *AimProvider) GetSpec() core.Spec {
	return &t.Spec
}

func (t *AimProvider) GetStatus() core.Status {
	return &t.Status
}

func (t *AimProvider) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *AimProvider) GetID() string {
	return t.Status.ID
}

func (t *AimProvider) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *AimProvider) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *AimProvider) GetEnvID() string {
	return t.Status.EnvID
}

func (t *AimProvider) GetOrgID() string {
	return t.Status.OrgID
}

func (t *AimProvider) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *AimProvider) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *AimProvider) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
