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

package service

import (
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/client"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

// catalogModelSourcesPath is the Agent Management collection of catalog sources.
// The Automation API has no kind for a model source, so this is the module the console uses.
const catalogModelSourcesPath = "catalog/sources"

type CatalogModelSources struct {
	*client.Client
}

func NewCatalogModelSources(client *client.Client) *CatalogModelSources {
	return &CatalogModelSources{Client: client}
}

// CreateOrUpdate converges the model source of this kind. The platform keeps one source of
// each kind and has no human-readable id, so an existing source is found by sourceKind, or by
// the id stored on the resource the last time it synced.
func (svc *CatalogModelSources) CreateOrUpdate(
	src *v1alpha1.CatalogModelSource,
) (*model.CatalogModelSourceState, error) {
	body := model.ToCatalogModelSourceBody(src)

	if src.Status.ID != "" {
		current, err := svc.Get(src.Status.ID)
		if err == nil && current.SourceKind == body.SourceKind {
			return svc.write(current.ID, body)
		}
		if err != nil && !gerrors.IsNotFound(err) {
			return nil, err
		}
	}

	found, err := svc.findByKind(body.SourceKind)
	if err != nil {
		return nil, err
	}
	if found != nil {
		return svc.write(found.ID, body)
	}

	created := new(model.CatalogModelSourceState)
	url := svc.GammaAimTarget(catalogModelSourcesPath)
	if err := svc.HTTP.Post(url.String(), body, created); err != nil {
		return nil, err
	}
	// A create of a kind the platform already has returns that source unchanged.
	if created.ID != "" && !created.SameDefinition(body) {
		return svc.write(created.ID, body)
	}
	return created, nil
}

func (svc *CatalogModelSources) write(id string, body model.CatalogModelSourceBody) (*model.CatalogModelSourceState, error) {
	current, err := svc.Get(id)
	if err != nil {
		return nil, err
	}
	if current.SameDefinition(body) {
		return current, nil
	}
	url := svc.GammaAimTarget(catalogModelSourcesPath).WithPath(id)
	if err := svc.HTTP.Put(url.String(), body, nil); err != nil {
		return nil, err
	}
	return svc.Get(id)
}

// Delete deletes the source the resource synced, and the models the platform deletes with it.
func (svc *CatalogModelSources) Delete(id string) error {
	if id == "" {
		return nil
	}
	url := svc.GammaAimTarget(catalogModelSourcesPath).WithPath(id)
	return svc.HTTP.Delete(url.String(), nil)
}

// Get reads one source by the id Agent Management gave it.
func (svc *CatalogModelSources) Get(id string) (*model.CatalogModelSourceState, error) {
	url := svc.GammaAimTarget(catalogModelSourcesPath).WithPath(id)
	state := new(model.CatalogModelSourceState)
	if err := svc.HTTP.Get(url.String(), state); err != nil {
		return nil, err
	}
	return state, nil
}

func (svc *CatalogModelSources) findByKind(sourceKind string) (*model.CatalogModelSourceState, error) {
	for _, page := range []string{"1", "0"} {
		rows, err := svc.list(sourceKind, page)
		if err != nil {
			if page == "0" && gerrors.IsBadRequest(err) {
				return nil, nil
			}
			return nil, err
		}
		for i := range rows {
			if rows[i].SourceKind == sourceKind {
				return &rows[i], nil
			}
		}
		if len(rows) > 0 {
			return nil, nil
		}
	}
	return nil, nil
}

func (svc *CatalogModelSources) list(sourceKind, page string) ([]model.CatalogModelSourceState, error) {
	url := svc.GammaAimTarget(catalogModelSourcesPath).
		WithQueryParam("sourceKind", sourceKind).
		WithQueryParam("page", page).
		WithQueryParam("perPage", "200")
	listed := new(modelSourcePage)
	if err := svc.HTTP.Get(url.String(), listed); err != nil {
		return nil, err
	}
	return listed.rows(), nil
}

// modelSourcePage is a page of catalog sources. The module answers one of these shapes.
type modelSourcePage struct {
	Content []model.CatalogModelSourceState `json:"content"`
	Data    []model.CatalogModelSourceState `json:"data"`
	Items   []model.CatalogModelSourceState `json:"items"`
}

func (p modelSourcePage) rows() []model.CatalogModelSourceState {
	if p.Content != nil {
		return p.Content
	}
	if p.Data != nil {
		return p.Data
	}
	return p.Items
}
