// Package vmcreate resumes a VM create whose result was lost.
package vmcreate

import (
	"context"
	"strconv"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/crossplane/upjet/v2/pkg/resource"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// NewResumeLostCreate returns the initializer of a VM managed resource.
//
// When the result of a create is not recorded, Crossplane refuses to go on: the
// external name of a resource the remote side names may never have been saved,
// and a second create would leave the first resource behind. A VM that names
// its VMID is named before the create, and Proxmox makes no second VM on a
// VMID, so the initializer gives the managed resource its VMID as external name
// and removes the create's pending mark. The next observe then finds the VM the
// lost create made, or finds none and creates it. A VM whose VMID Proxmox
// picks stays refused.
func NewResumeLostCreate(kube client.Client) managed.Initializer {
	return &resumeLostCreate{kube: kube}
}

type resumeLostCreate struct {
	kube client.Client
}

func (r *resumeLostCreate) Initialize(ctx context.Context, mg xpresource.Managed) error {
	if !meta.ExternalCreateIncomplete(mg) {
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
	vmID, ok := params["vm_id"].(float64)
	if !ok || vmID <= 0 {
		return nil
	}
	if meta.GetExternalName(mg) == "" {
		meta.SetExternalName(mg, strconv.FormatInt(int64(vmID), 10))
	}
	meta.RemoveAnnotations(mg, meta.AnnotationKeyExternalCreatePending)
	return errors.Wrap(r.kube.Update(ctx, mg), "cannot update the managed resource")
}
