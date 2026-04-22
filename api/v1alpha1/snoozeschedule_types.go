/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// SnoozeScheduleSpec defines the desired state of SnoozeSchedule.
type SnoozeScheduleSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// Foo is an example field of SnoozeSchedule. Edit snoozeschedule_types.go to remove/update
	Foo string `json:"foo,omitempty"`
}

// SnoozeScheduleStatus defines the observed state of SnoozeSchedule.
type SnoozeScheduleStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
type SnoozeSchedule struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`

    Spec   SnoozeScheduleSpec   `json:"spec,omitempty"`
    Status SnoozeScheduleStatus `json:"status,omitempty"`
}


// SnoozeSchedule is the Schema for the snoozeschedules API.
type SnoozeScheduleSpec struct {
    // Cron expression for when to scale down (e.g., "0 20 * * *")
    SnoozeTime string `json:"snoozeTime"`

    // Cron expression for when to scale up (e.g., "0 8 * * *")
    WakeTime string `json:"wakeTime"`

    // Optional: Standard IANA TimeZone (defaults to UTC)
    TimeZone string `json:"timeZone,omitempty"`
}

// +kubebuilder:object:root=true

// SnoozeScheduleList contains a list of SnoozeSchedule.
type SnoozeScheduleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SnoozeSchedule `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SnoozeSchedule{}, &SnoozeScheduleList{})
}
