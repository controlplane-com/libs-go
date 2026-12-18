package validate

import (
	"encoding/json"
	"sort"
	"strings"
)

// UnmodifiableChanges ports nodelibs/schema unmodifiableChanges: the dotted paths of
// values under an `unmodifiable` rule that are set in before and changed or gone in
// after, in the same order (keys sorted per level, depth first).
func (r *Rule) UnmodifiableChanges(before, after any) []string {
	var out []string
	r.unmodifiableChanges(before, after, nil, &out)
	return out
}

func (r *Rule) unmodifiableChanges(before, after any, path []string, out *[]string) {
	if r == nil || before == nil {
		return
	}
	if r.meta.unmodifiable {
		if !jsonEqual(before, after) {
			*out = append(*out, strings.Join(path, "."))
		}
		return
	}
	bm, ok := before.(map[string]any)
	if !ok || r.typ != tObject {
		return
	}
	am, _ := after.(map[string]any)
	keys := make([]string, 0, len(bm))
	for k := range bm {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	st := &evalState{ctx: &Context{}}
	for _, k := range keys {
		child, declared := r.keys[k]
		if !declared {
			child = r.matchPattern(k, append(append([]string(nil), path...), k), st)
		}
		var av any
		if am != nil {
			av = am[k]
		}
		child.unmodifiableChanges(bm[k], av, append(append([]string(nil), path...), k), out)
	}
}

func jsonEqual(a, b any) bool {
	ab, err1 := json.Marshal(a)
	bb, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && string(ab) == string(bb)
}
