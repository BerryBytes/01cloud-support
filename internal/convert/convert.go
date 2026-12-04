// Package convert provides checked integer conversions between protobuf
// field types and database model types.
//
// Inbound IDs are validated rather than clamped: a zero primary key makes
// gorm v1 insert instead of update, or update/delete without a key scope,
// so an invalid ID must never reach the database layer.
package convert

import (
	"math"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ID converts an inbound protobuf ID to a database primary key.
// It returns an InvalidArgument error for IDs that are zero or negative.
func ID(v int64) (uint, error) {
	if v <= 0 {
		return 0, status.Errorf(codes.InvalidArgument, "invalid id %d", v)
	}
	return uint(v), nil
}

// NonNegativeID converts an inbound protobuf ID that may be zero (unset),
// leaving the "required" check to the caller's validation. It returns an
// InvalidArgument error for negative IDs.
func NonNegativeID(v int64) (uint, error) {
	if v < 0 {
		return 0, status.Errorf(codes.InvalidArgument, "invalid id %d", v)
	}
	return uint(v), nil
}

// ToInt64 converts a database ID to a protobuf int64, saturating at math.MaxInt64.
func ToInt64(v uint) int64 {
	if uint64(v) > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(v)
}

// ToUint64 converts a non-negative database value to a protobuf uint64.
// Negative values become 0.
func ToUint64(v int64) uint64 {
	if v < 0 {
		return 0
	}
	return uint64(v)
}

// UnixSeconds returns t as Unix seconds for protobuf timestamps.
// Times before the Unix epoch become 0.
func UnixSeconds(t time.Time) uint64 {
	return ToUint64(t.Unix())
}

// ToInt32 converts a count to int32, saturating at the int32 bounds.
func ToInt32[T ~int | ~int64](v T) int32 {
	switch {
	case int64(v) > math.MaxInt32:
		return math.MaxInt32
	case int64(v) < math.MinInt32:
		return math.MinInt32
	default:
		return int32(v)
	}
}
