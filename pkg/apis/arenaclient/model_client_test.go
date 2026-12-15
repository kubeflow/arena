// Copyright 2026 The Kubeflow Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package arenaclient

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// When the model client cannot be created, the job's model labels are
// returned as they are instead of looking them up in MLflow.
func TestSearchModelVersionByJobLabelsWithoutModelClient(t *testing.T) {
	mlflow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer mlflow.Close()
	t.Setenv("MLFLOW_TRACKING_URI", mlflow.URL)

	labels := map[string]string{"modelName": "mnist", "modelVersion": "1"}

	got := searchModelVersionByJobLabels("default", nil, labels)
	assert.Equal(t, "mnist", got.Name)
	assert.Equal(t, "1", got.Version)
}
