// Package vmcreate resumes a VM create whose result was lost.
package vmcreate

import (
	"context"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/crossplane/upjet/v2/pkg/resource"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// processStart is when this provider process started.
var processStart = time.Now()

// NewResumeLostCreate returns the initializer of a VM managed resource.
//
// When the result of a create is not recorded, Crossplane refuses to go on: a
// second create of a resource the remote side names could leave the first one
// behind. The initializer removes the create's pending mark, as
// crossplane-runtime does for a resource with a deterministic external name,
// only where the outcome of the create can still be known: a VM whose
// spec.forProvider sets its VMID, as Proxmox refuses a clone onto a VMID it
// has, and a create this process started, as its Terraform workspace still
// holds the create, running or done. A create an earlier process started, a VM
// whose VMID Proxmox picks and a VM being deleted stay refused.
func NewResumeLostCreate(kube client.Client) managed.Initializer {
	return &resumeLostCreate{kube: kube, since: processStart}
}

type resumeLostCreate struct {
	kube client.Client
	// since is when this process started: a create marked pending at or before it may be an earlier process's.
	since time.Time
}

func (r *resumeLostCreate) Initialize(ctx context.Context, mg xpresource.Managed) error {
	if !meta.ExternalCreateIncomplete(mg) || meta.WasDeleted(mg) || !meta.GetExternalCreatePending(mg).After(r.since) {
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
