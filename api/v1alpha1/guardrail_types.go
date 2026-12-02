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

var _ core.ContextAwareObject = &Guardrail{}
var _ core.Spec = &GuardrailSpec{}
var _ core.Status = &GuardrailStatus{}
var _ core.ConditionAware = &Guardrail{}

// GuardrailPolicy is one policy of a guardrail.
type GuardrailPolicy struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// +kubebuilder:validation:Required
	Policy string `json:"policy"`
	// +kubebuilder:validation:Optional
	Enabled *bool `json:"enabled,omitempty"`
	// +kubebuilder:validation:Optional
	Configuration *utils.GenericStringMap `json:"configuration,omitempty"`
}

// GuardrailSpec defines the desired state of a guardrail.
// +kubebuilder:object:generate=true
// +kubebuilder:validation:XValidation:rule="self.name == oldSelf.name",message="name is immutable"
type GuardrailSpec struct {
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// +kubebuilder:validation:Optional
	Description *string `json:"description,omitempty"`
	// Phase is REQUEST or RESPONSE.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=REQUEST;RESPONSE
	// +kubebuilder:default=REQUEST
	Phase string `json:"phase,omitempty"`
	// APITypes defaults to llm-proxy.
	// +kubebuilder:validation:Optional
	APITypes []string `json:"apiTypes,omitempty"`
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	Policies []GuardrailPolicy `json:"policies"`
	// ProxyRefs are the LLM proxy APIs this guardrail is attached to.
	// +kubebuilder:validation:Optional
	ProxyRefs []refs.NamespacedName `json:"proxyRefs,omitempty"`
	// Reference to a ManagementContext that determines which APIM instance this resource is reconciled in.
	Context *refs.NamespacedName `json:"contextRef,omitempty"`
}

func (spec *GuardrailSpec) Hash() string {
	return hash.Calculate(spec)
}

// GuardrailStatus defines the observed state of a guardrail.
type GuardrailStatus struct {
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

func (s *GuardrailStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *Guardrail:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *GuardrailStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *Guardrail:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}
	return nil
}

func (s *GuardrailStatus) IsFailed() bool {
	if s.Conditions != nil {
		for _, condition := range s.Conditions {
			if condition.Status == metav1.ConditionFalse {
				return true
			}
		}
	}
	return false
}

func (s *GuardrailStatus) SetProcessingStatus(core.ProcessingStatus) {
	// unused
}

// Guardrail is a guardrail deployed in Agent Management and attached to LLM proxies.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.spec.phase`
// +kubebuilder:resource:shortName=graviteeguardrails
// +kubebuilder:storageversion
type Guardrail struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              GuardrailSpec   `json:"spec,omitempty"`
	Status            GuardrailStatus `json:"status,omitempty"`
}

// GuardrailList contains a list of Guardrail resources.
// +kubebuilder:object:root=true
type GuardrailList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Guardrail `json:"items"`
}

func (t *Guardrail) GetRef() core.ObjectRef {
	return &refs.NamespacedName{Name: t.Name, Namespace: t.Namespace}
}

func (t *Guardrail) GetSpec() core.Spec {
	return &t.Spec
}

func (t *Guardrail) GetStatus() core.Status {
	return &t.Status
}

func (t *Guardrail) IsBeingDeleted() bool {
	return !t.ObjectMeta.DeletionTimestamp.IsZero()
}

func (t *Guardrail) GetID() string {
	return t.Status.ID
}

func (t *Guardrail) HasContext() bool {
	return t.Spec.Context != nil
}

func (t *Guardrail) ContextRef() core.ObjectRef {
	return t.Spec.Context
}

func (t *Guardrail) GetEnvID() string {
	return t.Status.EnvID
}

func (t *Guardrail) GetOrgID() string {
	return t.Status.OrgID
}

func (t *Guardrail) PopulateIDs(_ core.ContextModel, _ bool) {
	// The id comes back from Agent Management.
}

func (t *Guardrail) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(t.Status.Conditions)
}

func (t *Guardrail) SetConditions(conditions []metav1.Condition) {
	t.Status.Conditions = conditions
}
