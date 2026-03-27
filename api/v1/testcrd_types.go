package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// TestCRDSpec defines the desired state
type TestCRDSpec struct {
	Text         string `json:"text"`
	DelaySeconds int    `json:"delaySeconds"`
}

// TestCRDStatus can hold status fields (optional)
type TestCRDStatus struct{}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
type TestCRD struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TestCRDSpec   `json:"spec,omitempty"`
	Status TestCRDStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type TestCRDList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TestCRD `json:"items"`
}

func init() {
	SchemeBuilder.Register(&TestCRD{}, &TestCRDList{})
}
