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

package llmproxycatalog

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/llmproxycatalog/internal"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/event"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/predicate"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/search"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/watch"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	util "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

type Reconciler struct {
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
	Watcher  watch.Interface
	Client   client.Client
}

// +kubebuilder:rbac:groups=gravitee.io,resources=llmproxycatalogs,verbs=get;list;watch;create;update;patch;delete;deletecollection
// +kubebuilder:rbac:groups=gravitee.io,resources=llmproxycatalogs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=gravitee.io,resources=llmproxycatalogs/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	item := &v1alpha1.LlmProxyCatalog{}
	if err := r.Client.Get(ctx, req.NamespacedName, item); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	item.SetNamespace(req.Namespace)
	events := event.NewRecorder(r.Recorder)
	k8s.ResetConditionsExceptAutomationAPI(item)
	dc := item.DeepCopy()

	_, err := util.CreateOrUpdate(ctx, k8s.GetClient(), item, func() error {
		util.AddFinalizer(item, core.LlmProxyCatalogFinalizer)
		k8s.AddAnnotation(item, core.LastSpecHashAnnotation, hash.Calculate(&item.Spec))

		if item.IsBeingDeleted() {
			if err := template.ReleaseReferences(ctx, item); err != nil {
				return err
			}
		} else if err := template.Compile(ctx, dc, true); err != nil {
			return err
		}

		var err error
		if item.IsBeingDeleted() {
			err = events.Record(event.Delete, item, func() error {
				if err := internal.Delete(ctx, dc); err != nil {
					return err
				}
				util.RemoveFinalizer(item, core.LlmProxyCatalogFinalizer)
				return nil
			})
		} else {
			err = events.Record(event.Update, item, func() error {
				return internal.CreateOrUpdate(ctx, dc)
			})
		}
		return err
	})

	if err := dc.GetStatus().DeepCopyTo(item); err != nil {
		return ctrl.Result{}, err
	}

	if err == nil {
		log.InfoEndReconcile(ctx, item)
		return ctrl.Result{}, internal.UpdateStatusSuccess(ctx, item)
	}

	if err := internal.UpdateStatusFailure(ctx, item, err); err != nil {
		return ctrl.Result{}, err
	}

	if errors.ShouldRetry(err, item.IsBeingDeleted()) {
		log.ErrorRequeuingReconcile(ctx, err, item)
		return ctrl.Result{}, err
	}

	log.ErrorAbortingReconcile(ctx, err, item)
	return ctrl.Result{}, nil
}

func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	newController := ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.LlmProxyCatalog{}).
		WithEventFilter(predicate.LastSpecHashPredicate{}).
		Watches(&v1alpha1.ManagementContext{}, r.Watcher.WatchContexts(search.LlmProxyCatalogContextField)).
		Watches(&v1alpha1.ApiV4Definition{}, r.Watcher.WatchContexts(search.LlmProxyCatalogAPIField)).
		Watches(&v1alpha1.CatalogModelSource{}, r.Watcher.WatchContexts(search.LlmProxyCatalogSourceField)).
		Watches(&v1alpha1.CatalogModel{}, r.Watcher.WatchContexts(search.LlmProxyCatalogModelField))

	if env.Config.EnableTemplating {
		newController.
			Watches(&corev1.Secret{}, r.Watcher.WatchTemplatingSource("llmproxycatalogs")).
			Watches(&corev1.ConfigMap{}, r.Watcher.WatchTemplatingSource("llmproxycatalogs"))
	}
	return newController.Complete(r)
}
