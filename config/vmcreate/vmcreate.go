// Package vmcreate resumes a VM create whose result was lost.
package vmcreate

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/crossplane/upjet/v2/pkg/resource"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// NewResumeLostCreate returns the initializer of a VM managed resource.
//
// When the result of a create is not recorded, Crossplane refuses to go on: a
// second create of a resource the remote side names could leave the first one
// behind. A VM whose spec.forProvider sets its VMID cannot have a second VM:
// Proxmox refuses a clone onto a VMID it has. So the initializer removes the
// create's pending mark, as crossplane-runtime does for a resource with a
// deterministic external name. The create then runs again: it makes the VM when
// none is on the VMID, and the Terraform provider takes the VM there as the
// clone's own when the VM has the clone's description. A VM whose VMID
// Proxmox picks stays refused, and so does a VM being deleted, whose observe
// starts from no state.
func NewResumeLostCreate(kube client.Client) managed.Initializer {
	return &resumeLostCreate{kube: kube}
}

type resumeLostCreate struct {
	kube client.Client
}

func (r *resumeLostCreate) Initialize(ctx context.Context, mg xpresource.Managed) error {
	if !meta.ExternalCreateIncomplete(mg) || meta.WasDeleted(mg) {
		return nil
	}
	tr, ok := mg.(resource.Terraformed)
	if !ok {
		return errors.New("managed resource is not a Terraform resource")
	}
	params, err := tr.GetParameters()
	if err != nil {
		return errors.Wrap(err, "cannot get the parameters of the managed resource")
	}
	if vmID, ok := params["vm_id"].(float64); !ok || vmID <= 0 {
		return nil
	}
	meta.RemoveAnnotations(mg, meta.AnnotationKeyExternalCreatePending)
	return errors.Wrap(r.kube.Update(ctx, mg), "cannot update the managed resource")
}
