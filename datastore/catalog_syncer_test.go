package datastore

import (
	"context"
	"errors"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestMergeDataStoreToCatalog(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("successfully merges all data to catalog", func(t *testing.T) {
		t.Parallel()

		// Create mocks for catalog and its stores
		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockCatalogAddressStore := NewMockMutableRefStoreV2[AddressRefKey, AddressRef](t)
		mockCatalogChainStore := NewMockMutableStoreV2[ChainMetadataKey, ChainMetadata](t)
		mockCatalogContractStore := NewMockMutableStoreV2[ContractMetadataKey, ContractMetadata](t)
		mockCatalogEnvStore := NewMockMutableUnaryStoreV2[EnvMetadata](t)

		// Create mocks for source datastore and its stores
		mockSourceDS := NewMockDataStore(t)
		mockSourceAddressStore := NewMockAddressRefStore(t)
		mockSourceChainStore := NewMockChainMetadataStore(t)
		mockSourceContractStore := NewMockContractMetadataStore(t)
		mockSourceEnvStore := NewMockEnvMetadataStore(t)

		// Setup test data
		testAddressRefs := []AddressRef{
			{
				Address:       "0xabc",
				ChainSelector: 3,
				Type:          "TestContract",
				Version:       semver.MustParse("3.0.0"),
				Qualifier:     "new",
			},
		}

		testChainMetadata := []ChainMetadata{
			{
				ChainSelector: 3,
				Metadata: map[string]interface{}{
					"field": "value3",
				},
			},
		}

		testContractMetadata := []ContractMetadata{
			{
				Address:       "0xdef",
				ChainSelector: 3,
				Metadata: map[string]interface{}{
					"name": "NewContract",
				},
			},
		}

		testEnvMetadata := EnvMetadata{
			Metadata: map[string]interface{}{
				"environment": "production",
			},
		}

		// Setup WithTransaction to execute the transaction logic
		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		// Setup source datastore expectations - fetch from source
		// Each store is called twice: once for Fetch, once for the DeletedRemoteKeys type assertion.
		mockSourceDS.EXPECT().Addresses().Return(mockSourceAddressStore).Times(2)
		mockSourceAddressStore.EXPECT().Fetch().Return(testAddressRefs, nil).Once()

		mockSourceDS.EXPECT().ChainMetadata().Return(mockSourceChainStore).Times(2)
		mockSourceChainStore.EXPECT().Fetch().Return(testChainMetadata, nil).Once()

		mockSourceDS.EXPECT().ContractMetadata().Return(mockSourceContractStore).Times(2)
		mockSourceContractStore.EXPECT().Fetch().Return(testContractMetadata, nil).Once()

		mockSourceDS.EXPECT().EnvMetadata().Return(mockSourceEnvStore).Once()
		mockSourceEnvStore.EXPECT().Get().Return(testEnvMetadata, nil).Once()

		// Setup catalog expectations - upsert to catalog
		mockTxCatalog.EXPECT().Addresses().Return(mockCatalogAddressStore).Times(1)
		mockCatalogAddressStore.EXPECT().Fetch(ctx).Return(nil, nil).Once()
		for _, ref := range testAddressRefs {
			mockCatalogAddressStore.EXPECT().Upsert(ctx, ref).Return(nil).Once()
		}

		mockTxCatalog.EXPECT().ChainMetadata().Return(mockCatalogChainStore).Times(1)
		for _, metadata := range testChainMetadata {
			key := NewChainMetadataKey(metadata.ChainSelector)
			mockCatalogChainStore.EXPECT().Upsert(ctx, key, metadata.Metadata).Return(nil).Once()
		}

		mockTxCatalog.EXPECT().ContractMetadata().Return(mockCatalogContractStore).Times(1)
		for _, metadata := range testContractMetadata {
			key := NewContractMetadataKey(metadata.ChainSelector, metadata.Address)
			mockCatalogContractStore.EXPECT().Upsert(ctx, key, metadata.Metadata).Return(nil).Once()
		}

		mockTxCatalog.EXPECT().EnvMetadata().Return(mockCatalogEnvStore).Once()
		mockCatalogEnvStore.EXPECT().Set(ctx, testEnvMetadata.Metadata).Return(nil).Once()

		// Execute
		err := MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog)

		// Assert
		require.NoError(t, err)
	})

	t.Run("skips env metadata when not set (ErrEnvMetadataNotSet)", func(t *testing.T) {
		t.Parallel()

		// Create mocks
		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)

		mockSourceDS := NewMockDataStore(t)
		mockSourceAddressStore := NewMockAddressRefStore(t)
		mockSourceChainStore := NewMockChainMetadataStore(t)
		mockSourceContractStore := NewMockContractMetadataStore(t)
		mockSourceEnvStore := NewMockEnvMetadataStore(t)

		// Setup WithTransaction
		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		// Setup source datastore expectations
		mockSourceDS.EXPECT().Addresses().Return(mockSourceAddressStore).Times(2)
		mockSourceAddressStore.EXPECT().Fetch().Return([]AddressRef{}, nil).Once()

		mockSourceDS.EXPECT().ChainMetadata().Return(mockSourceChainStore).Times(2)
		mockSourceChainStore.EXPECT().Fetch().Return([]ChainMetadata{}, nil).Once()

		mockSourceDS.EXPECT().ContractMetadata().Return(mockSourceContractStore).Times(2)
		mockSourceContractStore.EXPECT().Fetch().Return([]ContractMetadata{}, nil).Once()

		mockSourceDS.EXPECT().EnvMetadata().Return(mockSourceEnvStore).Once()
		mockSourceEnvStore.EXPECT().Get().Return(EnvMetadata{}, ErrEnvMetadataNotSet).Once()

		// Execute - should succeed because ErrEnvMetadataNotSet is acceptable
		err := MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog)

		// Assert
		require.NoError(t, err)
	})

	t.Run("returns error when address fetch fails", func(t *testing.T) {
		t.Parallel()

		// Create mocks
		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockSourceDS := NewMockDataStore(t)
		mockSourceAddressStore := NewMockAddressRefStore(t)

		// Setup WithTransaction
		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		// Setup source datastore to fail on address fetch
		mockSourceDS.EXPECT().Addresses().Return(mockSourceAddressStore)
		mockSourceAddressStore.EXPECT().Fetch().Return(nil, errors.New("connection error"))

		// Execute
		err := MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog)

		// Assert
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to fetch address references from source store")
		require.ErrorContains(t, err, "connection error")
	})

	t.Run("returns error when chain metadata fetch fails", func(t *testing.T) {
		t.Parallel()

		// Create mocks
		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockSourceDS := NewMockDataStore(t)
		mockSourceAddressStore := NewMockAddressRefStore(t)
		mockSourceChainStore := NewMockChainMetadataStore(t)

		// Setup WithTransaction
		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		// Setup source datastore
		mockSourceDS.EXPECT().Addresses().Return(mockSourceAddressStore)
		mockSourceAddressStore.EXPECT().Fetch().Return([]AddressRef{}, nil)

		mockSourceDS.EXPECT().ChainMetadata().Return(mockSourceChainStore)
		mockSourceChainStore.EXPECT().Fetch().Return(nil, errors.New("database error"))

		// Execute
		err := MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog)

		// Assert
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to fetch chain metadata from source store")
		require.ErrorContains(t, err, "database error")
	})

	t.Run("returns error when contract metadata fetch fails", func(t *testing.T) {
		t.Parallel()

		// Create mocks
		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockSourceDS := NewMockDataStore(t)
		mockSourceAddressStore := NewMockAddressRefStore(t)
		mockSourceChainStore := NewMockChainMetadataStore(t)
		mockSourceContractStore := NewMockContractMetadataStore(t)

		// Setup WithTransaction
		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		// Setup source datastore
		mockSourceDS.EXPECT().Addresses().Return(mockSourceAddressStore)
		mockSourceAddressStore.EXPECT().Fetch().Return([]AddressRef{}, nil)

		mockSourceDS.EXPECT().ChainMetadata().Return(mockSourceChainStore)
		mockSourceChainStore.EXPECT().Fetch().Return([]ChainMetadata{}, nil)

		mockSourceDS.EXPECT().ContractMetadata().Return(mockSourceContractStore)
		mockSourceContractStore.EXPECT().Fetch().Return(nil, errors.New("network timeout"))

		// Execute
		err := MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog)

		// Assert
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to fetch contract metadata from source store")
		require.ErrorContains(t, err, "network timeout")
	})

	t.Run("returns error when env metadata fetch fails with non-ErrEnvMetadataNotSet error", func(t *testing.T) {
		t.Parallel()

		// Create mocks
		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockSourceDS := NewMockDataStore(t)
		mockSourceAddressStore := NewMockAddressRefStore(t)
		mockSourceChainStore := NewMockChainMetadataStore(t)
		mockSourceContractStore := NewMockContractMetadataStore(t)
		mockSourceEnvStore := NewMockEnvMetadataStore(t)

		// Setup WithTransaction
		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		// Setup source datastore
		mockSourceDS.EXPECT().Addresses().Return(mockSourceAddressStore)
		mockSourceAddressStore.EXPECT().Fetch().Return([]AddressRef{}, nil)

		mockSourceDS.EXPECT().ChainMetadata().Return(mockSourceChainStore)
		mockSourceChainStore.EXPECT().Fetch().Return([]ChainMetadata{}, nil)

		mockSourceDS.EXPECT().ContractMetadata().Return(mockSourceContractStore)
		mockSourceContractStore.EXPECT().Fetch().Return([]ContractMetadata{}, nil)

		mockSourceDS.EXPECT().EnvMetadata().Return(mockSourceEnvStore)
		mockSourceEnvStore.EXPECT().Get().Return(EnvMetadata{}, errors.New("connection timeout"))

		// Execute
		err := MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog)

		// Assert
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to fetch environment metadata from source store")
		require.ErrorContains(t, err, "connection timeout")
	})

	t.Run("returns error when address upsert fails", func(t *testing.T) {
		t.Parallel()

		// Create mocks
		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockCatalogAddressStore := NewMockMutableRefStoreV2[AddressRefKey, AddressRef](t)

		mockSourceDS := NewMockDataStore(t)
		mockSourceAddressStore := NewMockAddressRefStore(t)

		testAddressRefs := []AddressRef{
			{
				Address:       "0x123",
				ChainSelector: 1,
				Type:          "contract",
				Version:       semver.MustParse("1.0.0"),
			},
		}

		// Setup WithTransaction
		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		// Setup source datastore
		mockSourceDS.EXPECT().Addresses().Return(mockSourceAddressStore)
		mockSourceAddressStore.EXPECT().Fetch().Return(testAddressRefs, nil)

		// Setup catalog to fail on upsert
		mockTxCatalog.EXPECT().Addresses().Return(mockCatalogAddressStore)
		mockCatalogAddressStore.EXPECT().Fetch(ctx).Return(nil, nil)
		mockCatalogAddressStore.EXPECT().Upsert(ctx, testAddressRefs[0]).Return(errors.New("upsert failed"))

		// Execute
		err := MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog)

		// Assert
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to upsert address reference to catalog")
		require.ErrorContains(t, err, "upsert failed")
	})

	t.Run("handles empty source datastore", func(t *testing.T) {
		t.Parallel()

		// Create mocks
		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockCatalogEnvStore := NewMockMutableUnaryStoreV2[EnvMetadata](t)

		mockSourceDS := NewMockDataStore(t)
		mockSourceAddressStore := NewMockAddressRefStore(t)
		mockSourceChainStore := NewMockChainMetadataStore(t)
		mockSourceContractStore := NewMockContractMetadataStore(t)
		mockSourceEnvStore := NewMockEnvMetadataStore(t)

		// Setup WithTransaction
		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		// Setup source datastore expectations - all stores are empty
		mockSourceDS.EXPECT().Addresses().Return(mockSourceAddressStore).Times(2)
		mockSourceAddressStore.EXPECT().Fetch().Return([]AddressRef{}, nil).Once()

		mockSourceDS.EXPECT().ChainMetadata().Return(mockSourceChainStore).Times(2)
		mockSourceChainStore.EXPECT().Fetch().Return([]ChainMetadata{}, nil).Once()

		mockSourceDS.EXPECT().ContractMetadata().Return(mockSourceContractStore).Times(2)
		mockSourceContractStore.EXPECT().Fetch().Return([]ContractMetadata{}, nil).Once()

		mockSourceDS.EXPECT().EnvMetadata().Return(mockSourceEnvStore).Once()
		mockSourceEnvStore.EXPECT().Get().Return(EnvMetadata{Metadata: map[string]interface{}{}}, nil).Once()

		// Setup catalog expectations - env metadata set only
		mockTxCatalog.EXPECT().EnvMetadata().Return(mockCatalogEnvStore).Once()
		mockCatalogEnvStore.EXPECT().Set(ctx, mock.Anything).Return(nil).Once()

		// Execute
		err := MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog)

		// Assert
		require.NoError(t, err)
	})

	t.Run("transaction rollback on error", func(t *testing.T) {
		t.Parallel()

		// Create mocks
		mockCatalog := NewMockCatalogStore(t)
		mockSourceDS := NewMockDataStore(t)

		// Setup WithTransaction to return an error (simulating rollback)
		expectedErr := errors.New("transaction rolled back")
		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).Return(expectedErr).Once()

		// Execute
		err := MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog)

		// Assert
		require.Error(t, err)
		assert.Equal(t, expectedErr, err)
	})

	t.Run("merges deletions to catalog", func(t *testing.T) {
		t.Parallel()

		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockCatalogAddressStore := NewMockMutableRefStoreV2[AddressRefKey, AddressRef](t)
		mockCatalogChainStore := NewMockMutableStoreV2[ChainMetadataKey, ChainMetadata](t)
		mockCatalogContractStore := NewMockMutableStoreV2[ContractMetadataKey, ContractMetadata](t)

		// Use a real MemoryDataStore so the type assertions in the syncer succeed.
		// RemoteDelete populates DeletedRemoteKeys (the field the syncer iterates).
		sourceDS := NewMemoryDataStore()

		addrKey := NewAddressRefKey(1, "TestContract", semver.MustParse("1.0.0"), "to-delete")
		require.NoError(t, sourceDS.AddressRefStore.RemoteDelete(addrKey))

		chainKey := NewChainMetadataKey(42)
		require.NoError(t, sourceDS.ChainMetadataStore.RemoteDelete(chainKey))

		contractKey := NewContractMetadataKey(99, "0xbeef")
		require.NoError(t, sourceDS.ContractMetadataStore.RemoteDelete(contractKey))

		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		// Fetch returns empty for all stores (records were deleted), so no upserts.
		// Delete is called once per deleted key.
		mockTxCatalog.EXPECT().Addresses().Return(mockCatalogAddressStore).Once()
		mockCatalogAddressStore.EXPECT().Delete(ctx, addrKey).Return(nil).Once()

		mockTxCatalog.EXPECT().ChainMetadata().Return(mockCatalogChainStore).Once()
		mockCatalogChainStore.EXPECT().Delete(ctx, chainKey).Return(nil).Once()

		mockTxCatalog.EXPECT().ContractMetadata().Return(mockCatalogContractStore).Once()
		mockCatalogContractStore.EXPECT().Delete(ctx, contractKey).Return(nil).Once()

		// Env metadata is not set in a fresh MemoryDataStore, syncer returns nil early.
		err := MergeDataStoreToCatalog(ctx, sourceDS.Seal(), mockCatalog)
		require.NoError(t, err)
	})

	t.Run("returns error when address ref delete fails", func(t *testing.T) {
		t.Parallel()

		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockCatalogAddressStore := NewMockMutableRefStoreV2[AddressRefKey, AddressRef](t)

		sourceDS := NewMemoryDataStore()
		addrKey := NewAddressRefKey(1, "TestContract", semver.MustParse("1.0.0"), "to-delete")
		require.NoError(t, sourceDS.AddressRefStore.RemoteDelete(addrKey))

		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		mockTxCatalog.EXPECT().Addresses().Return(mockCatalogAddressStore).Once()
		mockCatalogAddressStore.EXPECT().Delete(ctx, addrKey).Return(errors.New("remote delete failed")).Once()

		err := MergeDataStoreToCatalog(ctx, sourceDS.Seal(), mockCatalog)
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to delete address reference from catalog")
		require.ErrorContains(t, err, "remote delete failed")
	})

	t.Run("returns error when chain metadata delete fails", func(t *testing.T) {
		t.Parallel()

		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockCatalogChainStore := NewMockMutableStoreV2[ChainMetadataKey, ChainMetadata](t)

		sourceDS := NewMemoryDataStore()
		chainKey := NewChainMetadataKey(42)
		require.NoError(t, sourceDS.ChainMetadataStore.RemoteDelete(chainKey))

		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		mockTxCatalog.EXPECT().ChainMetadata().Return(mockCatalogChainStore).Once()
		mockCatalogChainStore.EXPECT().Delete(ctx, chainKey).Return(errors.New("remote delete failed")).Once()

		err := MergeDataStoreToCatalog(ctx, sourceDS.Seal(), mockCatalog)
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to delete chain metadata from catalog")
		require.ErrorContains(t, err, "remote delete failed")
	})

	t.Run("returns error when contract metadata delete fails", func(t *testing.T) {
		t.Parallel()

		mockCatalog := NewMockCatalogStore(t)
		mockTxCatalog := NewMockCatalogStore(t)
		mockCatalogContractStore := NewMockMutableStoreV2[ContractMetadataKey, ContractMetadata](t)

		sourceDS := NewMemoryDataStore()
		contractKey := NewContractMetadataKey(99, "0xbeef")
		require.NoError(t, sourceDS.ContractMetadataStore.RemoteDelete(contractKey))

		mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
			func(ctx context.Context, fn TransactionLogic) error {
				return fn(ctx, mockTxCatalog)
			},
		).Once()

		mockTxCatalog.EXPECT().ContractMetadata().Return(mockCatalogContractStore).Once()
		mockCatalogContractStore.EXPECT().Delete(ctx, contractKey).Return(errors.New("remote delete failed")).Once()

		err := MergeDataStoreToCatalog(ctx, sourceDS.Seal(), mockCatalog)
		require.Error(t, err)
		require.ErrorContains(t, err, "failed to delete contract metadata from catalog")
		require.ErrorContains(t, err, "remote delete failed")
	})
}

func TestMergeDataStoreToCatalog_AddressRefs(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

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
		sourceRefs   []AddressRef
		wantUpserted []AddressRef
		wantErr      string
	}{
		{
			name:         "upserts all refs when the catalog is empty",
			sourceRefs:   []AddressRef{newRef("0x1", "a"), newRef("0x2", "b")},
			wantUpserted: []AddressRef{newRef("0x1", "a"), newRef("0x2", "b")},
		},
		{
			name:         "treats a not found error as an empty catalog",
			fetchErr:     ErrAddressRefNotFound,
			sourceRefs:   []AddressRef{newRef("0x1", "a")},
			wantUpserted: []AddressRef{newRef("0x1", "a")},
		},
		{
			name:        "skips refs that are equal to the catalog refs",
			catalogRefs: []AddressRef{newRef("0x1", "a", "x"), newRef("0x2", "b")},
			sourceRefs:  []AddressRef{newRef("0x1", "a", "x"), newRef("0x2", "b")},
		},
		{
			name:         "upserts only the refs that changed or are new",
			catalogRefs:  []AddressRef{newRef("0x1", "a"), newRef("0x2", "b")},
			sourceRefs:   []AddressRef{newRef("0x1", "a"), newRef("0x9", "b"), newRef("0x3", "c")},
			wantUpserted: []AddressRef{newRef("0x9", "b"), newRef("0x3", "c")},
		},
		{
			name:         "upserts a ref when only the labels differ",
			catalogRefs:  []AddressRef{newRef("0x1", "a", "x")},
			sourceRefs:   []AddressRef{newRef("0x1", "a", "y")},
			wantUpserted: []AddressRef{newRef("0x1", "a", "y")},
		},
		{
			name:       "returns an error when the catalog fetch fails",
			fetchErr:   errors.New("connection error"),
			sourceRefs: []AddressRef{newRef("0x1", "a")},
			wantErr:    "failed to fetch address references from catalog: connection error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockCatalog := NewMockCatalogStore(t)
			mockTxCatalog := NewMockCatalogStore(t)
			mockCatalogAddressStore := NewMockMutableRefStoreV2[AddressRefKey, AddressRef](t)

			sourceDS := NewMemoryDataStore()
			for _, ref := range tt.sourceRefs {
				require.NoError(t, sourceDS.Addresses().Add(ref))
			}

			mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
				func(ctx context.Context, fn TransactionLogic) error {
					return fn(ctx, mockTxCatalog)
				},
			).Once()

			mockTxCatalog.EXPECT().Addresses().Return(mockCatalogAddressStore).Once()
			mockCatalogAddressStore.EXPECT().Fetch(ctx).Return(tt.catalogRefs, tt.fetchErr).Once()
			for _, ref := range tt.wantUpserted {
				mockCatalogAddressStore.EXPECT().Upsert(ctx, ref).Return(nil).Once()
			}

			err := MergeDataStoreToCatalog(ctx, sourceDS.Seal(), mockCatalog)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)

				return
			}
			require.NoError(t, err)
		})
	}
}

// A MemoryDataStore cannot hold two refs with the same key, but a source store can. The last ref
// for a key must win, as it does when every ref is upserted.
func TestMergeDataStoreToCatalog_AddressRefsWithDuplicateKeys(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	newRef := func(address string) AddressRef {
		return AddressRef{
			Address:       address,
			ChainSelector: 1,
			Type:          "TestContract",
			Version:       semver.MustParse("1.0.0"),
			Qualifier:     "a",
		}
	}
	catalogRef := newRef("0x1")
	first := newRef("0x9")
	// The second ref equals the catalog ref, but the first ref was upserted before it. The second
	// ref must be upserted too, or the catalog would keep the first ref.
	second := newRef("0x1")

	mockCatalog := NewMockCatalogStore(t)
	mockTxCatalog := NewMockCatalogStore(t)
	mockCatalogAddressStore := NewMockMutableRefStoreV2[AddressRefKey, AddressRef](t)

	emptyDS := NewMemoryDataStore()
	mockSourceDS := NewMockDataStore(t)
	mockSourceAddressStore := NewMockAddressRefStore(t)

	mockCatalog.EXPECT().WithTransaction(ctx, mock.Anything).RunAndReturn(
		func(ctx context.Context, fn TransactionLogic) error {
			return fn(ctx, mockTxCatalog)
		},
	).Once()

	// Each source store is called twice: once for Fetch, once for the DeletedRemoteKeys type assertion.
	mockSourceDS.EXPECT().Addresses().Return(mockSourceAddressStore).Times(2)
	mockSourceAddressStore.EXPECT().Fetch().Return([]AddressRef{first, second}, nil).Once()
	mockSourceDS.EXPECT().ChainMetadata().Return(emptyDS.ChainMetadata()).Times(2)
	mockSourceDS.EXPECT().ContractMetadata().Return(emptyDS.ContractMetadata()).Times(2)
	mockSourceDS.EXPECT().EnvMetadata().Return(emptyDS.EnvMetadata()).Once()

	mockTxCatalog.EXPECT().Addresses().Return(mockCatalogAddressStore).Once()
	mockCatalogAddressStore.EXPECT().Fetch(ctx).Return([]AddressRef{catalogRef}, nil).Once()
	firstUpsert := mockCatalogAddressStore.EXPECT().Upsert(ctx, first).Return(nil).Once()
	mockCatalogAddressStore.EXPECT().Upsert(ctx, second).Return(nil).Once().NotBefore(firstUpsert)

	require.NoError(t, MergeDataStoreToCatalog(ctx, mockSourceDS, mockCatalog))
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

			assert.Equal(t, tt.want, addressRefsEqual(base, tt.other))
			assert.Equal(t, tt.want, addressRefsEqual(tt.other, base), "the check must be symmetric")
		})
	}
}
