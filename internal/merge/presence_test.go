package merge

import (
	"maps"
	"testing"
)

// Each matrix is indexed by store state, then leaf state. Distinguishing an
// absent key from a present empty secret is essential for deletion semantics.
func TestMerge_PresenceMatrix(t *testing.T) {
	states := []struct {
		name string
		vals map[string]string
	}{
		{"absent", nil},
		{"empty", m("SECRET", "")},
		{"value", m("SECRET", "value")},
	}
	want := [3][3][3]Op{
		{ // no base value
			{OpNone, OpTakeLeaf, OpTakeLeaf},
			{OpTakeStore, OpNone, OpConflict},
			{OpTakeStore, OpConflict, OpNone},
		},
		{ // empty base value
			{OpDelete, OpDelete, OpConflict},
			{OpDelete, OpNone, OpTakeLeaf},
			{OpConflict, OpTakeStore, OpNone},
		},
		{ // nonempty base value
			{OpDelete, OpConflict, OpDelete},
			{OpConflict, OpNone, OpTakeStore},
			{OpDelete, OpTakeLeaf, OpNone},
		},
	}
	for baseIndex, base := range states {
		for storeIndex, store := range states {
			for leafIndex, leaf := range states {
				t.Run("base="+base.name+"/store="+store.name+"/leaf="+leaf.name, func(t *testing.T) {
					storeBefore, leafBefore, baseBefore := maps.Clone(store.vals), maps.Clone(leaf.vals), maps.Clone(base.vals)
					results := Merge(store.vals, leaf.vals, base.vals)
					if baseIndex == 0 && storeIndex == 0 && leafIndex == 0 {
						if len(results) != 0 {
							t.Fatalf("absent key produced results: %v", results)
						}
					} else {
						if len(results) != 1 {
							t.Fatalf("want one result, got %d", len(results))
						}
						result := results[0]
						if result.Key != "SECRET" || result.Op != want[baseIndex][storeIndex][leafIndex] {
							t.Fatalf("unexpected decision: %+v; want op %d", result, want[baseIndex][storeIndex][leafIndex])
						}
						for _, source := range []struct {
							got  Val
							vals map[string]string
						}{{result.Store, store.vals}, {result.Leaf, leaf.vals}, {result.Base, base.vals}} {
							value, present := source.vals["SECRET"]
							if source.got.Set() != present || source.got.Value() != value {
								t.Fatalf("source value lost presence or content: %+v", source.got)
							}
						}
					}
					if HasConflict(results) != (want[baseIndex][storeIndex][leafIndex] == OpConflict) {
						t.Fatal("incorrect conflict status")
					}
					if !maps.Equal(store.vals, storeBefore) || !maps.Equal(leaf.vals, leafBefore) || !maps.Equal(base.vals, baseBefore) {
						t.Fatal("merge mutated an input")
					}
				})
			}
		}
	}
}
