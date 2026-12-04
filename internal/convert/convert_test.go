package convert

import (
	"math"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestID(t *testing.T) {
	for _, v := range []int64{0, -1, math.MinInt64} {
		if _, err := ID(v); status.Code(err) != codes.InvalidArgument {
			t.Errorf("ID(%d): want InvalidArgument, got %v", v, err)
		}
	}
	if got, err := ID(42); err != nil || got != 42 {
		t.Errorf("ID(42) = %d, %v; want 42, nil", got, err)
	}
}

func TestNonNegativeID(t *testing.T) {
	if _, err := NonNegativeID(-1); status.Code(err) != codes.InvalidArgument {
		t.Errorf("NonNegativeID(-1): want InvalidArgument, got %v", err)
	}
	cases := []struct {
		in   int64
		want uint
	}{{0, 0}, {7, 7}}
	for _, c := range cases {
		if got, err := NonNegativeID(c.in); err != nil || got != c.want {
			t.Errorf("NonNegativeID(%d) = %d, %v; want %d", c.in, got, err, c.want)
		}
	}
}

func TestToInt64(t *testing.T) {
	if got := ToInt64(5); got != 5 {
		t.Errorf("ToInt64(5) = %d", got)
	}
	if got := ToInt64(math.MaxUint); got != math.MaxInt64 {
		t.Errorf("ToInt64(MaxUint) = %d, want MaxInt64", got)
	}
}

func TestUnixSeconds(t *testing.T) {
	if got := UnixSeconds(time.Unix(1700000000, 0)); got != 1700000000 {
		t.Errorf("UnixSeconds = %d", got)
	}
	if got := UnixSeconds(time.Time{}); got != 0 {
		t.Errorf("UnixSeconds(zero time) = %d, want 0", got)
	}
}

func TestToInt32(t *testing.T) {
	cases := []struct {
		in   int64
		want int32
	}{
		{12, 12},
		{math.MaxInt64, math.MaxInt32},
		{math.MinInt64, math.MinInt32},
	}
	for _, c := range cases {
		if got := ToInt32(c.in); got != c.want {
			t.Errorf("ToInt32(%d) = %d, want %d", c.in, got, c.want)
		}
	}
	if got := ToInt32(3); got != 3 {
		t.Errorf("ToInt32[int](3) = %d", got)
	}
}
