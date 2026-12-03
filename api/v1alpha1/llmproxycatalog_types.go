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

var _ core.ContextAwareObject = &LlmProxyCatalog{}
var _ core.Spec = &LlmProxyCatalogSpec{}
var _ core.Status = &LlmProxyCatalogStatus{}
var _ core.ConditionAware = &LlmProxyCatalog{}

// LlmProxyCatalogProvider is one catalog source attached to an LLM proxy.
type LlmProxyCatalogProvider struct {
	// +kubebuilder:validation:Required
	SourceRef refs.NamespacedName `json:"sourceRef"`
	// Credentials are the key sent with the source, such as apiKey or bearer. They are not read back.
	// +kubebuilder:validation:Optional
	Credentials *utils.GenericStringMap `json:"credentials,omitempty"`
	// Secondary marks the endpoint Gamma writes for this source as the failover endpoint.
	// Gamma saves every endpoint as primary, so this is written on the API afterwards.
	// +kubebuilder:validation:Optional
	Secondary *bool `json:"secondary,omitempty"`
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	Models []LlmProxyCatalogModel `json:"models"`
}

// LlmProxyCatalogModel is a catalog model the proxy exposes, with the names it is asked under.
type LlmProxyCatalogModel struct {
	// +kubebuilder:validation:Required
	ModelRef refs.NamespacedName `json:"modelRef"`
	// +kubebuilder:validation:Optional
	Aliases []string `json:"aliases,omitempty"`
	// ParametersOverride is JSON text sent with the model, such as a reasoning effort.
	// +kubebuilder:validation:Optional
	ParametersOverride *string `json:"parametersOverride,omitempty"`
}

// LlmProxyCatalogSpec defines the desired state of an LLM proxy catalog.
// +kubebuilder:object:generate=true
type LlmProxyCatalogSpec struct {
	// APIRef is the ApiV4Definition of the LLM proxy.
	// +kubebuilder:validation:Required
	APIRef refs.NamespacedName `json:"apiRef"`
	// Providers are taken from catalog model sources, in order.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	Providers []LlmProxyCatalogProvider `json:"providers"`
	// Deploy publishes the API after the providers are saved. Defaults to true.
	// +kubebuilder:validation:Optional
	Deploy *bool `json:"deploy,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *LlmProxyCatalogSpec) Hash() string {
	return hash.Calculate(spec)
}

// LlmProxyCatalogStatus defines the observed state of an LLM proxy catalog.
type LlmProxyCatalogStatus struct {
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

func (s *LlmProxyCatalogStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *LlmProxyCatalog:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *LlmProxyCatalogStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *LlmProxyCatalog:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *LlmProxyCatalogStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *LlmProxyCatalogStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// LlmProxyCatalog is the catalog providers of an LLM proxy. They are written on the Agent Management module after the API exists, then the API is deployed.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="API",type=string,JSONPath=`.spec.apiRef.name`
// +kubebuilder:resource:shortName=graviteellmproxycatalogs
// +kubebuilder:storageversion
type LlmProxyCatalog struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              LlmProxyCatalogSpec   `json:"spec,omitempty"`
	Status            LlmProxyCatalogStatus `json:"status,omitempty"`
}

// LlmProxyCatalogList contains a list of LlmProxyCatalog resources.
// +kubebuilder:object:root=true
type LlmProxyCatalogList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []LlmProxyCatalog `json:"items"`
}

func (t *LlmProxyCatalog) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *LlmProxyCatalog) GetSpec() core.Spec {
	return &t.Spec
}

func (t *LlmProxyCatalog) GetStatus() core.Status {
	return &t.Status
}

func (t *LlmProxyCatalog) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *LlmProxyCatalog) GetID() string {
	return t.Status.ID
}

func (t *LlmProxyCatalog) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *LlmProxyCatalog) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *LlmProxyCatalog) GetEnvID() string {
	return t.Status.EnvID
}

func (t *LlmProxyCatalog) GetOrgID() string {
	return t.Status.OrgID
}

func (t *LlmProxyCatalog) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *LlmProxyCatalog) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *LlmProxyCatalog) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
