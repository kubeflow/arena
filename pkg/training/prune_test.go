// Copyright 2024 The Kubeflow Authors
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

package training

import (
	"testing"

	rayv1 "github.com/ray-project/kuberay/ray-operator/apis/ray/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kubeflow/arena/pkg/operators/et-operator/api/v1alpha1"
)

func TestIsFinishedStatus(t *testing.T) {
	testcases := map[string]bool{
		"SUCCEEDED":              true,
		"FAILED":                 true,
		"STOPPED":                true,
		"KILLED":                 true,
		"Terminated":             true,
		"MAX_WAIT_TIME_EXCEEDED": true,
		"RUNNING":                false,
		"PENDING":                false,
		"QUEUING":                false,
		"SUBMITTED":              false,
		"SUBMISSION_FAILED":      false,
		"SCALING":                false,
		"SUSPENDED":              false,
		"UNKNOWN":                false,
		"":                       false,
	}

	for status, expected := range testcases {
		if actual := isFinishedStatus(status); actual != expected {
			t.Errorf("status %q: expected %v, got %v", status, expected, actual)
		}
	}
}

func TestGetStatusOfFinishedJobs(t *testing.T) {
	timedOut := &v1alpha1.TrainingJob{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "test",
			Annotations: map[string]string{spotInstanceJobStatusAnnotation: "timeout"},
		},
	}
	timedOut.Status.Phase = "Failed"
	pendingPod := &corev1.Pod{Status: corev1.PodStatus{Phase: corev1.PodPending}}

	notSubmitted := &rayv1.RayJob{}
	notSubmitted.Status.JobDeploymentStatus = rayv1.JobDeploymentStatusFailed
	deadlineExceeded := &rayv1.RayJob{}
	deadlineExceeded.Status.JobStatus = rayv1.JobStatusRunning
	deadlineExceeded.Status.JobDeploymentStatus = rayv1.JobDeploymentStatusFailed

	testcases := map[string]struct {
		job      TrainingJob
		expected string
	}{
		"ETJob that waited too long":        {&ETJob{trainingjob: timedOut, chiefPod: pendingPod}, "MAX_WAIT_TIME_EXCEEDED"},
		"DeepSpeedJob that waited too long": {&DeepSpeedJob{trainingjob: timedOut, chiefPod: pendingPod}, "MAX_WAIT_TIME_EXCEEDED"},
		"RayJob that was not submitted":     {&RayJob{rayJob: notSubmitted}, "FAILED"},
		"RayJob that exceeded its deadline": {&RayJob{rayJob: deadlineExceeded}, "FAILED"},
	}

	for name, tc := range testcases {
		t.Run(name, func(t *testing.T) {
			if actual := tc.job.GetStatus(); actual != tc.expected {
				t.Errorf("expected %s, got %s", tc.expected, actual)
			}
		})
	}
}
