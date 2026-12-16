package vmcreate

import (
	"context"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/test"
	"github.com/google/go-cmp/cmp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/valkiriaaquatica/provider-proxmox-bpg/apis/namespaced/virtualenvironmentvm/v1alpha1"
)

const (
	earlier = "2026-12-16T16:15:50Z"
	later   = "2026-12-16T16:16:34Z"
)

// vm returns a VM managed resource with the given annotations and, when vmID is not zero, that VMID.
func vm(vmID float64, annotations map[string]string) *v1alpha1.EnvironmentVM {
	mg := &v1alpha1.EnvironmentVM{}
	mg.SetAnnotations(annotations)
	if vmID != 0 {
		mg.Spec.ForProvider.VMID = &vmID
	}
	return mg
}

// deleting marks the managed resource as being deleted.
func deleting(mg *v1alpha1.EnvironmentVM) *v1alpha1.EnvironmentVM {
	now := metav1.Now()
	mg.SetDeletionTimestamp(&now)
	return mg
}

func TestResumeLostCreate(t *testing.T) {
	// lost returns the annotations of a create whose result was not recorded; Initialize changes them in place.
	lost := func() map[string]string {
		return map[string]string{
			meta.AnnotationKeyExternalCreateSucceeded: earlier,
			meta.AnnotationKeyExternalCreatePending:   later,
		}
	}
	errBoom := errors.New("boom")

	cases := map[string]struct {
		mg        *v1alpha1.EnvironmentVM
		updateErr error
		// want is the annotations the managed resource is updated with, nil when it is not updated.
		want    map[string]string
		wantErr bool
	}{
		"CreateRecorded": {
			mg: vm(100000025, map[string]string{
				meta.AnnotationKeyExternalCreatePending:   earlier,
				meta.AnnotationKeyExternalCreateSucceeded: later,
			}),
		},
		"NoCreateYet": {
			mg: vm(100000025, nil),
		},
		"LostCreateWithVMID": {
			mg:   vm(100000025, lost()),
			want: map[string]string{meta.AnnotationKeyExternalCreateSucceeded: earlier},
		},
		"LostCreateKeepsItsExternalName": {
			mg: vm(100000025, map[string]string{
				meta.AnnotationKeyExternalCreateSucceeded: earlier,
				meta.AnnotationKeyExternalCreatePending:   later,
				meta.AnnotationKeyExternalName:            "100000099",
			}),
			want: map[string]string{
				meta.AnnotationKeyExternalCreateSucceeded: earlier,
				meta.AnnotationKeyExternalName:            "100000099",
			},
		},
		"LostCreateWithoutVMID": {
			mg: vm(0, lost()),
		},
		"LostCreateBeingDeleted": {
			mg: deleting(vm(100000025, lost())),
		},
		"UpdateFails": {
			mg:        vm(100000025, lost()),
			updateErr: errBoom,
			want:      map[string]string{meta.AnnotationKeyExternalCreateSucceeded: earlier},
			wantErr:   true,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var updated map[string]string
			kube := &test.MockClient{MockUpdate: func(_ context.Context, obj client.Object, _ ...client.UpdateOption) error {
				updated = obj.GetAnnotations()
				return tc.updateErr
			}}
			err := NewResumeLostCreate(kube).Initialize(context.Background(), tc.mg)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Initialize() error = %v, want error %t", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, updated); diff != "" {
				t.Errorf("updated annotations (-want +got):\n%s", diff)
			}
			if tc.want != nil && meta.ExternalCreateIncomplete(tc.mg) {
				t.Errorf("the create is still incomplete after Initialize")
			}
		})
	}
}
