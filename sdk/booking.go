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
	"math"
	"time"

	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// Booking is a time in which a backend runs the jobs of one user.
type Booking struct {
	ID string
	// UserID is whose it is, or empty: only they and administrators are told.
	UserID   string
	StartsAt time.Time
	EndsAt   time.Time
}

// BookingRules is what a backend allows in a booking.
type BookingRules struct {
	MinLength time.Duration
	MaxLength time.Duration
	// MaxPerDay is how many bookings of one user may start on a day, in UTC.
	MaxPerDay int
	// MaxIdleTime is how long the user may run nothing before the backend runs jobs of others meanwhile.
	MaxIdleTime time.Duration
	// MaxDaysAhead is how many days ahead a booking may start.
	MaxDaysAhead int
}

// BookingRules asks the cloud what the backend allows in a booking.
func (b *Backend) BookingRules(ctx context.Context) (BookingRules, error) {
	rules, err := callUntilDone(ctx, func() (layer.BookingRules, error) { return layer.BackendGetBookingRules(b.handle) })
	if err != nil {
		return BookingRules{}, err
	}
	return BookingRules{
		MinLength:    newDuration(rules.MinLength),
		MaxLength:    newDuration(rules.MaxLength),
		MaxPerDay:    int(rules.MaxPerDay),
		MaxIdleTime:  newDuration(rules.MaxIdleTime),
		MaxDaysAhead: int(rules.MaxDaysAhead),
	}, nil
}

// Bookings lists the bookings of the backend that have not ended, by when they start.
func (b *Backend) Bookings(ctx context.Context) ([]Booking, error) {
	return newBookings(callUntilDone(ctx, func() (*layer.Bookings, error) { return layer.BackendGetBookings(b.handle) }))
}

// MyBookings lists those of the Bookings that are the token's user's own.
func (b *Backend) MyBookings(ctx context.Context) ([]Booking, error) {
	return newBookings(callUntilDone(ctx, func() (*layer.Bookings, error) { return layer.BackendGetMyBookings(b.handle) }))
}

// CreateBooking books the backend, and gives the id of the booking. Meanwhile it runs only the jobs of the token's user.
// The token must be for no project, as for ChangeBooking and CancelBooking.
func (b *Backend) CreateBooking(ctx context.Context, startsAt, endsAt time.Time) (string, error) {
	return callUntilDone(ctx, func() (string, error) {
		return layer.BackendCreateBooking(b.handle, getUnixSeconds(startsAt), getUnixSeconds(endsAt))
	})
}

// ChangeBooking moves a booking that has not started to other times. One that cannot be moved there stays as it is.
func (b *Backend) ChangeBooking(ctx context.Context, bookingID string, startsAt, endsAt time.Time) error {
	return sendUntilDone(ctx, func() error {
		return layer.BackendChangeBooking(b.handle, &bookingID, getUnixSeconds(startsAt), getUnixSeconds(endsAt))
	})
}

// CancelBooking cancels a booking that has not started.
func (b *Backend) CancelBooking(ctx context.Context, bookingID string) error {
	return sendUntilDone(ctx, func() error { return layer.BackendCancelBooking(b.handle, &bookingID) })
}

// newBookings reads the bookings of the library, and frees them.
func newBookings(list *layer.Bookings, err error) ([]Booking, error) {
	if err != nil {
		return nil, err
	}
	defer list.Close()
	count, err := layer.BookingsGetCount(list)
	if err != nil {
		return nil, err
	}
	bookings := make([]Booking, count)
	for index := range bookings {
		found, err := layer.BookingsGetBooking(list, index)
		if err != nil {
			return nil, err
		}
		bookings[index] = Booking{
			ID:       *found.Id,
			UserID:   *found.UserId,
			StartsAt: newTime(found.StartsAt),
			EndsAt:   newTime(found.EndsAt),
		}
	}
	return bookings, nil
}

// newTime makes a time of the seconds since 1970.
func newTime(seconds float64) time.Time {
	return time.UnixMicro(int64(math.Round(seconds * 1e6))).UTC()
}

// getUnixSeconds gives the seconds from 1970 to a time.
func getUnixSeconds(moment time.Time) float64 {
	return float64(moment.UnixMicro()) / 1e6
}

// newDuration reads a number of seconds.
func newDuration(seconds float64) time.Duration {
	return time.Duration(seconds * float64(time.Second))
}
