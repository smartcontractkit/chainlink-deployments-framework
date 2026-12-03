package datastore

import (
	"context"
	"errors"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/require"
)

// recordingAddressStore is a catalog address store that serves a fixed list of refs and records
// the refs that are upserted. The other methods of the embedded interface are not used.
type recordingAddressStore struct {
	MutableRefStoreV2[AddressRefKey, AddressRef]

	catalogRefs []AddressRef
	fetchErr    error
	upsertErr   error
	upserted    []AddressRef
}

func (s *recordingAddressStore) Fetch(context.Context) ([]AddressRef, error) {
	return s.catalogRefs, s.fetchErr
}

func (s *recordingAddressStore) Upsert(_ context.Context, ref AddressRef) error {
	if s.upsertErr != nil {
		return s.upsertErr
	}
	s.upserted = append(s.upserted, ref)

	return nil
}

func TestUpsertChangedAddressRefs(t *testing.T) {
	t.Parallel()

	newRef := func(address, qualifier string, labels ...string) AddressRef {
		return AddressRef{
			Address:       address,
			ChainSelector: 1,
			Type:          "TestContract",
			Version:       semver.MustParse("1.0.0"),
			Qualifier:     qualifier,
			Labels:        NewLabelSet(labels...),
		}
	}

	tests := []struct {
		name         string
		catalogRefs  []AddressRef
		fetchErr     error
		upsertErr    error
		source       []AddressRef
		wantUpserted []AddressRef
		wantErr      string
	}{
		{
			name:         "upserts all refs when the catalog is empty",
			source:       []AddressRef{newRef("0x1", "a"), newRef("0x2", "b")},
			wantUpserted: []AddressRef{newRef("0x1", "a"), newRef("0x2", "b")},
		},
		{
			name:         "treats a not found error as an empty catalog",
			fetchErr:     ErrAddressRefNotFound,
			source:       []AddressRef{newRef("0x1", "a")},
			wantUpserted: []AddressRef{newRef("0x1", "a")},
		},
		{
			name:        "skips refs that are equal to the catalog refs",
			catalogRefs: []AddressRef{newRef("0x1", "a", "x"), newRef("0x2", "b")},
			source:      []AddressRef{newRef("0x1", "a", "x"), newRef("0x2", "b")},
		},
		{
			name:         "upserts only the refs that changed or are new",
			catalogRefs:  []AddressRef{newRef("0x1", "a"), newRef("0x2", "b")},
			source:       []AddressRef{newRef("0x1", "a"), newRef("0x9", "b"), newRef("0x3", "c")},
			wantUpserted: []AddressRef{newRef("0x9", "b"), newRef("0x3", "c")},
		},
		{
			name:         "upserts a ref when only the labels differ",
			catalogRefs:  []AddressRef{newRef("0x1", "a", "x")},
			source:       []AddressRef{newRef("0x1", "a", "y")},
			wantUpserted: []AddressRef{newRef("0x1", "a", "y")},
		},
		{
			name:        "the last ref for a key wins when the source holds the key twice",
			catalogRefs: []AddressRef{newRef("0x1", "a")},
			// The second ref equals the catalog ref, but the first ref was upserted before it.
			// The second ref must be upserted too, or the catalog would keep the first ref.
			source:       []AddressRef{newRef("0x9", "a"), newRef("0x1", "a")},
			wantUpserted: []AddressRef{newRef("0x9", "a"), newRef("0x1", "a")},
		},
		{
			name:     "returns an error when the fetch fails",
			fetchErr: errors.New("connection error"),
			source:   []AddressRef{newRef("0x1", "a")},
			wantErr:  "failed to fetch address references from catalog: connection error",
		},
		{
			name:      "returns an error when an upsert fails",
			upsertErr: errors.New("upsert failed"),
			source:    []AddressRef{newRef("0x1", "a")},
			wantErr:   "failed to upsert address reference to catalog: upsert failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			store := &recordingAddressStore{
				catalogRefs: tt.catalogRefs,
				fetchErr:    tt.fetchErr,
				upsertErr:   tt.upsertErr,
			}

			err := upsertChangedAddressRefs(context.Background(), store, tt.source)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				require.Empty(t, store.upserted)

				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantUpserted, store.upserted)
		})
	}
}

func TestAddressRefsEqual(t *testing.T) {
	t.Parallel()

	base := AddressRef{
		Address:       "0x1",
		ChainSelector: 1,
		Type:          "TestContract",
		Version:       semver.MustParse("1.0.0"),
		Qualifier:     "a",
		Labels:        NewLabelSet("x"),
	}
	with := func(f func(r *AddressRef)) AddressRef {
		r := base.Clone()
		f(&r)

		return r
	}

	tests := []struct {
		name  string
		other AddressRef
		want  bool
	}{
		{name: "same content", other: base.Clone(), want: true},
		{name: "other address", other: with(func(r *AddressRef) { r.Address = "0x2" })},
		{name: "other chain selector", other: with(func(r *AddressRef) { r.ChainSelector = 2 })},
		{name: "other type", other: with(func(r *AddressRef) { r.Type = "Other" })},
		{name: "other qualifier", other: with(func(r *AddressRef) { r.Qualifier = "b" })},
		{name: "other version", other: with(func(r *AddressRef) { r.Version = semver.MustParse("1.0.1") })},
		{name: "nil version", other: with(func(r *AddressRef) { r.Version = nil })},
		{name: "other labels", other: with(func(r *AddressRef) { r.Labels = NewLabelSet("y") })},
		{name: "no labels", other: with(func(r *AddressRef) { r.Labels = NewLabelSet() })},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want, addressRefsEqual(base, tt.other))
			require.Equal(t, tt.want, addressRefsEqual(tt.other, base), "the check must be symmetric")
		})
	}
}
