package store

import (
	"reflect"
	"testing"
)

func TestIgnoredCellIsolation(t *testing.T) {
	store := Store{Targets: map[string]Target{
		"app": {
			DefaultEnv: {
				Buildtime: TierMap{
					"ZEBRA":   {Ignore: true},
					"ALPHA":   {Ignore: true},
					"MANAGED": {Ciphertext: "opaque"},
				},
				Runtime: TierMap{"RUNTIME": {Ignore: true}},
			},
			"production": {Buildtime: TierMap{"PRODUCTION": {Ignore: true}}},
		},
		"other": {DefaultEnv: {Buildtime: TierMap{"OTHER": {Ignore: true}}}},
	}}

	for _, test := range []struct {
		name string
		path string
		env  string
		tier Tier
		want []string
	}{
		{"buildtime sorted", "app", DefaultEnv, Buildtime, []string{"ALPHA", "ZEBRA"}},
		{"runtime isolated", "app", DefaultEnv, Runtime, []string{"RUNTIME"}},
		{"environment isolated", "app", "production", Buildtime, []string{"PRODUCTION"}},
		{"target isolated", "other", DefaultEnv, Buildtime, []string{"OTHER"}},
		{"missing target", "missing", DefaultEnv, Buildtime, nil},
		{"missing environment", "app", "missing", Buildtime, nil},
		{"missing tier", "other", DefaultEnv, Runtime, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := store.IgnoredNames(test.path, test.env, test.tier); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("IgnoredNames() = %v, want %v", got, test.want)
			}
			for _, key := range []string{"ALPHA", "ZEBRA", "MANAGED", "RUNTIME", "PRODUCTION", "OTHER", "MISSING"} {
				want := false
				for _, ignored := range test.want {
					want = want || key == ignored
				}
				if got := store.Ignored(test.path, test.env, test.tier, key); got != want {
					t.Errorf("Ignored(%q) = %v, want %v", key, got, want)
				}
			}
		})
	}

	// Callers can modify the returned names without changing the store or a
	// later result, including the deterministic order.
	names := store.IgnoredNames("app", DefaultEnv, Buildtime)
	names[0] = "REPLACED"
	if got := store.IgnoredNames("app", DefaultEnv, Buildtime); !reflect.DeepEqual(got, []string{"ALPHA", "ZEBRA"}) {
		t.Fatalf("mutating returned names changed subsequent lookup: %v", got)
	}
}

func TestIgnoredEmptyStore(t *testing.T) {
	for _, store := range []Store{{}, {Targets: map[string]Target{"app": nil}}} {
		if store.Ignored("app", DefaultEnv, Buildtime, "KEY") {
			t.Error("empty store reports an ignored key")
		}
		if got := store.IgnoredNames("app", DefaultEnv, Buildtime); len(got) != 0 {
			t.Errorf("empty store reports ignored names: %v", got)
		}
	}
}
