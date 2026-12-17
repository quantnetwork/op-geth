// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package pathdb

import (
	"fmt"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/ethdb"
)

// indexBlockStats walks every index metadata entry of the given history type
// and reports the number of index blocks referenced by the metadata, how many
// of them only hold history IDs below tail, and the number of index block
// records stored in the database.
func indexBlockStats(t *testing.T, db ethdb.KeyValueStore, typ historyType, tail uint64) (total, stale, stored int) {
	t.Helper()

	type section struct {
		meta  []byte
		block []byte
		elem  elementType
	}
	var sections []section
	switch typ {
	case typeStateHistory:
		sections = []section{
			{rawdb.StateHistoryAccountMetadataPrefix, rawdb.StateHistoryAccountBlockPrefix, typeAccount},
			{rawdb.StateHistoryStorageMetadataPrefix, rawdb.StateHistoryStorageBlockPrefix, typeStorage},
		}
	case typeTrienodeHistory:
		sections = []section{
			{rawdb.TrienodeHistoryMetadataPrefix, rawdb.TrienodeHistoryBlockPrefix, typeTrienode},
		}
	default:
		t.Fatalf("unknown history type %v", typ)
	}
	parser := &indexPruner{}
	for _, s := range sections {
		it := db.NewIterator(s.meta, nil)
		for it.Next() {
			ident, bsize := parser.identFromKey(it.Key(), s.meta, s.elem)
			descList, err := parseIndex(it.Value(), bsize)
			if err != nil {
				it.Release()
				t.Fatalf("Failed to parse index of %v: %v", ident, err)
			}
			for _, desc := range descList {
				total++
				if desc.max < tail {
					stale++
				}
			}
		}
		it.Release()

		it = db.NewIterator(s.block, nil)
		for it.Next() {
			stored++
		}
		it.Release()
	}
	return total, stale, stored
}

// TestHistoryIndexPrunedOutsideWindow checks, through the database, that in
// archive mode with a finite history window for both the state history and
// the trienode history, the index entries of histories that dropped out of
// the window are removed from both indexes, while the state histories inside
// the window stay readable.
func TestHistoryIndexPrunedOutsideWindow(t *testing.T) {
	maxDiffLayers = 4
	defer func() {
		maxDiffLayers = 128
	}()
	// Prune on every tail advance so the test does not need tens of
	// thousands of histories.
	threshold := indexPruningThreshold
	indexPruningThreshold = 1
	defer func() {
		indexPruningThreshold = threshold
	}()

	const window = 16
	env := newTester(t, &testerConfig{
		layers:          64,
		stateHistory:    window,
		trienodeHistory: window,
		enableIndex:     true,
	})
	defer env.release()

	if env.db.stateIndexer == nil || env.db.trienodeIndexer == nil {
		t.Fatal("Both the state and the trienode history indexers should be enabled")
	}
	// Tail advances are only passed to the pruner once the initial indexing
	// has completed: wait for it, then move the window forward again.
	for _, indexer := range []*historyIndexer{env.db.stateIndexer, env.db.trienodeIndexer} {
		select {
		case <-indexer.initer.done:
		case <-time.After(time.Minute):
			t.Fatalf("The initial %v indexing has not completed", indexer.typ)
		}
	}
	env.extend(32)
	waitIndexing(env.db)

	checks := []struct {
		typ     historyType
		freezer ethdb.AncientStore
	}{
		{typeStateHistory, env.db.stateFreezer},
		{typeTrienodeHistory, env.db.trienodeFreezer},
	}
	for _, c := range checks {
		ftail, err := c.freezer.Tail()
		if err != nil {
			t.Fatalf("Failed to read the %v freezer tail: %v", c.typ, err)
		}
		if ftail == 0 {
			t.Fatalf("No %v history has dropped out of the window", c.typ)
		}
		tail := ftail + 1 // the id of the oldest history kept

		// The pruner runs in the background, give it time to finish.
		var (
			total, stale, stored int
			deadline             = time.Now().Add(10 * time.Second)
		)
		for {
			total, stale, stored = indexBlockStats(t, env.db.diskdb, c.typ, tail)
			if (stale == 0 && stored == total) || time.Now().After(deadline) {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if total == 0 {
			t.Fatalf("The %v index is empty", c.typ)
		}
		if stale != 0 {
			t.Fatalf("%d of %d %v index blocks only hold histories below the window tail %d", stale, total, c.typ, tail)
		}
		if stored != total {
			t.Fatalf("%v index block records left behind, stored %d, referenced %d", c.typ, stored, total)
		}
	}
	// The state histories inside the window must still be readable.
	var (
		dl = env.db.tree.bottom()
		hr = newStateHistoryReader(env.db.diskdb, env.db.stateFreezer)
	)
	for i, root := range env.roots {
		if root == dl.rootHash() {
			break
		}
		if err := checkHistoricalState(env, root, uint64(i+1), hr); err != nil {
			t.Fatal(fmt.Errorf("history %d: %w", i+1, err))
		}
	}
}
