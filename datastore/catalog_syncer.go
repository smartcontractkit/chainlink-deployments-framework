package datastore

import (
	"context"
	"errors"
	"fmt"
)

// MergeDataStoreToCatalog merges data from a source DataStore (either full local state or changeset-specific)
// into a remote CatalogStore within a transaction. This ensures atomic updates - either all data is
// successfully merged or the entire operation is rolled back on failure.
//
// This function serves two purposes:
// 1. Initial sync: sync entire local datastore to catalog (full state push)
// 2. Ongoing operations: merge changeset artifacts into catalog (incremental updates)
//
// The operation is transactional to prevent partial failures that could lead to data inconsistencies.
func MergeDataStoreToCatalog(ctx context.Context, sourceDS DataStore, catalog CatalogStore) error {
	return catalog.WithTransaction(ctx, func(ctx context.Context, txCatalog BaseCatalogStore) error {
		// Merge all address references to the catalog
		addressRefs, err := sourceDS.Addresses().Fetch()
		if err != nil {
			return fmt.Errorf("failed to fetch address references from source store: %w", err)
		}

		if len(addressRefs) > 0 {
			if mergeErr := upsertChangedAddressRefs(ctx, txCatalog.Addresses(), addressRefs); mergeErr != nil {
				return mergeErr
			}
		}

		if src, ok := sourceDS.Addresses().(*MemoryAddressRefStore); ok {
			for _, dk := range src.DeletedRemoteKeys {
				key, keyErr := NewAddressRefKeyFromString(dk)
				if keyErr != nil {
					return fmt.Errorf("failed to parse address ref key: %w", keyErr)
				}
				if deleteErr := txCatalog.Addresses().Delete(ctx, key); deleteErr != nil {
					return fmt.Errorf("failed to delete address reference from catalog: %w", deleteErr)
				}
			}
		}

		// Merge all chain metadata to the catalog
		chainMetadata, err := sourceDS.ChainMetadata().Fetch()
		if err != nil {
			return fmt.Errorf("failed to fetch chain metadata from source store: %w", err)
		}

		for _, metadata := range chainMetadata {
			key := NewChainMetadataKey(metadata.ChainSelector)
			if upsertErr := txCatalog.ChainMetadata().Upsert(ctx, key, metadata.Metadata); upsertErr != nil {
				return fmt.Errorf("failed to upsert chain metadata to catalog: %w", upsertErr)
			}
		}

		if src, ok := sourceDS.ChainMetadata().(*MemoryChainMetadataStore); ok {
			for _, dk := range src.DeletedRemoteKeys {
				key, keyErr := NewChainMetadataKeyFromString(dk)
				if keyErr != nil {
					return fmt.Errorf("failed to parse chain metadata key: %w", keyErr)
				}
				if deleteErr := txCatalog.ChainMetadata().Delete(ctx, key); deleteErr != nil {
					return fmt.Errorf("failed to delete chain metadata from catalog: %w", deleteErr)
				}
			}
		}

		// Merge all contract metadata to the catalog
		contractMetadata, err := sourceDS.ContractMetadata().Fetch()
		if err != nil {
			return fmt.Errorf("failed to fetch contract metadata from source store: %w", err)
		}

		for _, metadata := range contractMetadata {
			key := NewContractMetadataKey(metadata.ChainSelector, metadata.Address)
			if upsertErr := txCatalog.ContractMetadata().Upsert(ctx, key, metadata.Metadata); upsertErr != nil {
				return fmt.Errorf("failed to upsert contract metadata to catalog: %w", upsertErr)
			}
		}

		if src, ok := sourceDS.ContractMetadata().(*MemoryContractMetadataStore); ok {
			for _, dk := range src.DeletedRemoteKeys {
				key, keyErr := NewContractMetadataKeyFromString(dk)
				if keyErr != nil {
					return fmt.Errorf("failed to parse contract metadata key: %w", keyErr)
				}
				if deleteErr := txCatalog.ContractMetadata().Delete(ctx, key); deleteErr != nil {
					return fmt.Errorf("failed to delete contract metadata from catalog: %w", deleteErr)
				}
			}
		}

		// Merge environment metadata to the catalog
		envMetadata, err := sourceDS.EnvMetadata().Get()
		if err != nil {
			if !errors.Is(err, ErrEnvMetadataNotSet) {
				return fmt.Errorf("failed to fetch environment metadata from source store: %w", err)
			}

			return nil
		}

		// Merge the environment metadata (upsert semantics)
		if setErr := txCatalog.EnvMetadata().Set(ctx, envMetadata.Metadata); setErr != nil {
			return fmt.Errorf("failed to set environment metadata in catalog: %w", setErr)
		}

		return nil
	})
}

// upsertChangedAddressRefs upserts the refs that are not in the catalog yet or that differ from
// the catalog record. It skips a ref that is already in the catalog with the same content.
//
// Each upsert is one request to the catalog, and the requests run in sequence. A source store
// that holds a full copy of the environment datastore, for example a changeset output or a local
// sync, then needs one request for each record, even if almost all of them did not change. This
// function reads the catalog refs with one request instead, and sends upserts only for the refs
// that changed. The result in the catalog is the same.
//
// The fetch is not paginated, so the address refs of the environment must fit in one response.
// The client refuses a response larger than 16 MiB. Loading the environment from the catalog
// (LoadDataStoreFromCatalog) fetches the same refs in the same way, so this function adds no new
// limit. The fetch must stay inside the transaction: after a receive error the client discards
// the stream, and the server scopes the transaction to that stream.
func upsertChangedAddressRefs(ctx context.Context, store MutableRefStoreV2[AddressRefKey, AddressRef], refs []AddressRef) error {
	catalogRefs, err := store.Fetch(ctx)
	if err != nil && !errors.Is(err, ErrAddressRefNotFound) {
		return fmt.Errorf("failed to fetch address references from catalog: %w", err)
	}

	known := make(map[string]AddressRef, len(catalogRefs))
	for _, ref := range catalogRefs {
		known[ref.Key().String()] = ref
	}

	for _, ref := range refs {
		key := ref.Key().String()
		if current, ok := known[key]; ok && addressRefsEqual(current, ref) {
			continue
		}

		if upsertErr := store.Upsert(ctx, ref); upsertErr != nil {
			return fmt.Errorf("failed to upsert address reference to catalog: %w", upsertErr)
		}
		// Keep the record up to date, so that a second ref with the same key is compared with
		// the first one. The last ref for a key must win, as it does without this check.
		known[key] = ref
	}

	return nil
}

// addressRefsEqual returns true if all fields of the two address refs are equal.
func addressRefsEqual(a, b AddressRef) bool {
	if a.Address != b.Address ||
		a.ChainSelector != b.ChainSelector ||
		a.Qualifier != b.Qualifier ||
		a.Type != b.Type {
		return false
	}

	if (a.Version == nil) != (b.Version == nil) || (a.Version != nil && !a.Version.Equal(b.Version)) {
		return false
	}

	return a.Labels.Equal(b.Labels)
}
