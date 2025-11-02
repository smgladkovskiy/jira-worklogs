//go:build unit

package checker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/smgladkovskiy/tasks/jiraWorklog/pkg/checker"
)

type handler struct{}

type testUseCase struct {
	checker.WithCheck

	requiredHandler *handler
	optionalHandler *handler `check:"optional"`
}

func TestWithCheck_ValueOrPointer_RequiredPresence(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		makeArg     func() (receiver any, arg any)
		expectError error
	}{
		{
			name: "value_missing_required",
			makeArg: func() (any, any) {
				uc := testUseCase{}

				return uc, uc
			},
			expectError: checker.ErrInitError,
		},
		{
			name: "value_with_required",
			makeArg: func() (any, any) {
				uc := testUseCase{requiredHandler: &handler{}}

				return uc, uc
			},
			expectError: nil,
		},
		{
			name: "pointer_missing_required",
			makeArg: func() (any, any) {
				uc := &testUseCase{}

				return uc, uc
			},
			expectError: checker.ErrInitError,
		},
		{
			name: "pointer_with_required",
			makeArg: func() (any, any) {
				uc := &testUseCase{requiredHandler: &handler{}}

				return uc, uc
			},
			expectError: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			recv, arg := tc.makeArg()

			var err error
			switch r := recv.(type) {
			case testUseCase:
				err = r.Check(arg)
			case *testUseCase:
				err = r.Check(arg)
			default:
				t.Fatalf("unexpected receiver type: %T", recv)
			}

			require.ErrorIs(t, err, tc.expectError)
		})
	}
}

type iface interface{ Name() string }

type impl struct{}

func (*impl) Name() string { return "impl" }

type ucWithIface struct {
	checker.WithCheck

	Req iface
	Opt iface `check:"optional"`
}

func TestWithCheck_InterfaceCases(t *testing.T) {
	t.Parallel()

	var (
		nilIface      iface
		typedNilIface iface = (*impl)(nil)
		nonNilIface   iface = &impl{}
	)

	cases := []struct {
		name        string
		value       iface
		expectError error
	}{
		{name: "nil_interface", value: nilIface, expectError: checker.ErrInitError},
		{name: "typed_nil", value: typedNilIface, expectError: checker.ErrInitError},
		{name: "non_nil", value: nonNilIface, expectError: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc := ucWithIface{Req: tc.value}
			err := uc.Check(uc)

			require.ErrorIs(t, err, tc.expectError)
		})
	}
}

type ucWithValues struct {
	checker.WithCheck

	IntVal int
	StrVal string
}

func TestWithCheck_ValueKindsAreIgnored(t *testing.T) {
	t.Parallel()

	uc := ucWithValues{}
	require.NoError(t, uc.Check(uc))
}

type ucOptional struct {
	checker.WithCheck

	ReqPtr   *handler
	OptPtr   *handler `check:"optional"`
	ReqIface iface
	OptIface iface `check:"optional"`
}

func TestWithCheck_OptionalTags_Table(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		build       func() ucOptional
		expectError error
	}{
		{
			name:        "missing_requireds",
			build:       func() ucOptional { return ucOptional{} },
			expectError: checker.ErrInitError,
		},
		{
			name:        "only_requireds_set",
			build:       func() ucOptional { return ucOptional{ReqPtr: &handler{}, ReqIface: &impl{}} },
			expectError: nil,
		},
		{
			name: "all_set",
			build: func() ucOptional {
				return ucOptional{ReqPtr: &handler{}, OptPtr: &handler{}, ReqIface: &impl{}, OptIface: &impl{}}
			},
			expectError: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc := tc.build()
			err := uc.Check(uc)

			require.ErrorIs(t, err, tc.expectError)
		})
	}
}

type ucWithEmptyInterface struct {
	checker.WithCheck

	Req any
	Opt any `check:"optional"`
}

func TestWithCheck_TypedNilInsideEmptyInterface_Table(t *testing.T) {
	t.Parallel()

	var (
		nilMap   map[string]int
		nilSlice []int
		nilFunc  func()
		nilChan  chan int
	)

	cases := []struct {
		name        string
		value       any
		expectError error
	}{
		{name: "map_nil", value: any(nilMap), expectError: checker.ErrInitError},
		{name: "slice_nil", value: any(nilSlice), expectError: checker.ErrInitError},
		{name: "func_nil", value: any(nilFunc), expectError: checker.ErrInitError},
		{name: "chan_nil", value: any(nilChan), expectError: checker.ErrInitError},
		{name: "map_non_nil", value: any(map[string]int{"a": 1}), expectError: nil},
		{name: "slice_non_nil", value: any([]int{1}), expectError: nil},
		{name: "func_non_nil", value: any(func() {}), expectError: nil},
		{name: "chan_non_nil", value: any(make(chan int, 1)), expectError: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc := ucWithEmptyInterface{Req: tc.value}
			err := uc.Check(uc)

			require.ErrorIs(t, err, tc.expectError)
		})
	}
}

func TestWithCheck_NilPointerArg(t *testing.T) {
	var uc *testUseCase

	var ucc checker.WithCheck

	require.ErrorIs(t, ucc.Check(uc), checker.ErrInitError)
}

func TestWithCheck_UnsupportedType(t *testing.T) {
	t.Parallel()

	var ucc checker.WithCheck

	require.ErrorIs(t, ucc.Check(42), checker.ErrInitError)
}
