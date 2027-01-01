// This code is part of qrace.
//
// (C) Copyright Chalmers Next Labs AB 2026
//
// This code is licensed under the Apache License, Version 2.0. You may
// obtain a copy of this license in the LICENSE file in the root directory
// of this source tree or at http://www.apache.org/licenses/LICENSE-2.0.
//
// Any modifications or derivative works of this code must retain this
// copyright notice, and modified files need to carry a notice indicating
// that they have been altered from the originals.
//

package qrace

import (
	"context"
	"time"

	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// Project is a group of users with time on the backends of a cloud.
type Project struct {
	ID          string
	Name        string
	Description string
	// IsPersonal is whether it is the one that a user has to themselves.
	IsPersonal bool
	// IsActive is whether it may run jobs.
	IsActive bool
	// IsPulseAllowed is whether its jobs may have pulses of their own.
	IsPulseAllowed bool
	// QPUSeconds is the time left on the backends, which its last job may have made negative.
	QPUSeconds float64
}

// RequestStatus is where a request is. Its String names it, as in "pending".
type RequestStatus int32

const (
	// RequestStatusPending: nobody has decided on it yet.
	RequestStatusPending = RequestStatus(layer.RequestStatusPending)
	// RequestStatusGranted: it was granted.
	RequestStatusGranted = RequestStatus(layer.RequestStatusGranted)
	// RequestStatusDeclined: it was declined.
	RequestStatusDeclined = RequestStatus(layer.RequestStatusDeclined)
	// RequestStatusWithdrawn: the one who asked took it back.
	RequestStatusWithdrawn = RequestStatus(layer.RequestStatusWithdrawn)
)

// String names the status.
func (s RequestStatus) String() string {
	switch s {
	case RequestStatusPending:
		return "pending"
	case RequestStatusGranted:
		return "granted"
	case RequestStatusDeclined:
		return "declined"
	case RequestStatusWithdrawn:
		return "withdrawn"
	default:
		return "unknown"
	}
}

// Request is what a user asked a cloud for, and what became of it.
type Request struct {
	ID string
	// Kind is what it asks for, as the cloud names it: "time", "new-project", "pulses" or "membership".
	Kind string
	// ProjectName is the name of the project it is about.
	ProjectName string
	// QPUSeconds is the time that it asks for, or 0 if it is for something else.
	QPUSeconds float64
	// Reason is why, as its user said.
	Reason string
	Status RequestStatus
	// Answer is what the one who decided had to say, or empty.
	Answer string
	// GrantedQPUSeconds is the time that it was granted, or 0.
	GrantedQPUSeconds float64
	CreatedAt         time.Time
}

// Projects lists the projects of the token's user, by name. The token must be for no project, as for Requests and
// CreateTimeRequest.
func (p *Provider) Projects(ctx context.Context) ([]Project, error) {
	list, err := callUntilDone(ctx, func() (*layer.Projects, error) { return layer.ProviderGetProjects(p.handle) })
	if err != nil {
		return nil, err
	}
	defer list.Close()
	count, err := layer.ProjectsGetCount(list)
	if err != nil {
		return nil, err
	}
	projects := make([]Project, count)
	for index := range projects {
		found, err := layer.ProjectsGetProject(list, index)
		if err != nil {
			return nil, err
		}
		projects[index] = Project{
			ID:             *found.Id,
			Name:           *found.Name,
			Description:    *found.Description,
			IsPersonal:     found.IsPersonal,
			IsActive:       found.IsActive,
			IsPulseAllowed: found.IsPulseAllowed,
			QPUSeconds:     found.QpuSeconds,
		}
	}
	return projects, nil
}

// Requests lists what the token's user asked for, the newest first, with the answers.
func (p *Provider) Requests(ctx context.Context) ([]Request, error) {
	list, err := callUntilDone(ctx, func() (*layer.Requests, error) { return layer.ProviderGetRequests(p.handle) })
	if err != nil {
		return nil, err
	}
	defer list.Close()
	count, err := layer.RequestsGetCount(list)
	if err != nil {
		return nil, err
	}
	requests := make([]Request, count)
	for index := range requests {
		found, err := layer.RequestsGetRequest(list, index)
		if err != nil {
			return nil, err
		}
		requests[index] = Request{
			ID:                *found.Id,
			Kind:              *found.Kind,
			ProjectName:       *found.ProjectName,
			QPUSeconds:        found.QpuSeconds,
			Reason:            *found.Reason,
			Status:            RequestStatus(found.Status),
			Answer:            *found.Answer,
			GrantedQPUSeconds: found.GrantedQpuSeconds,
			CreatedAt:         newTime(found.CreatedAt),
		}
	}
	return requests, nil
}

// CreateTimeRequest asks the administrators for more time for a project, for a reason that they read, and gives the id
// of the request. Their answer is in Requests, once they have decided.
func (p *Provider) CreateTimeRequest(
	ctx context.Context, projectID string, qpuSeconds float64, reason string,
) (string, error) {
	return callUntilDone(ctx, func() (string, error) {
		return layer.ProviderCreateTimeRequest(p.handle, &projectID, qpuSeconds, &reason)
	})
}
