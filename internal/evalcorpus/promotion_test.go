package evalcorpus

import (
	"strings"
	"testing"
)

func promoIndex(entries ...IndexEntry) *Index { return &Index{SchemaVersion: 1, Entries: entries} }

func promoEntry(p string, st Status, files ...string) IndexEntry {
	return IndexEntry{Task: "TASK-0001", Path: p, Runner: "r", Asserts: "a", Release: "R0", Status: st, Files: files}
}

const (
	registryPath = "eval/index.json"
	implPath     = "internal/x/x.go"
)

// TestCheckPromotion: a status promotion is accepted only in a diff that
// touches eval/index.json and at least one of the eval's own files.
func TestCheckPromotion(t *testing.T) {
	cases := []struct {
		name       string
		base, head *Index
		changed    []string
		ok         bool
	}{
		{"promotion with its file changed", promoIndex(promoEntry("eval/a/b", StatusPlanned)),
			promoIndex(promoEntry("eval/a/b", StatusPassing, implPath)), []string{registryPath, implPath}, true},
		{"promotion-only diff", promoIndex(promoEntry("eval/a/b", StatusPlanned)),
			promoIndex(promoEntry("eval/a/b", StatusPassing, implPath)), []string{registryPath}, false},
		{"registry changed without implementation evidence", promoIndex(promoEntry("eval/a/b", StatusPlanned)),
			promoIndex(promoEntry("eval/a/b", StatusPassing, implPath)), []string{implPath}, false},
		{"new planned registration needs no file", promoIndex(),
			promoIndex(promoEntry("eval/a/b", StatusPlanned)), []string{registryPath}, true},
		{"new implemented entry without evidence", promoIndex(),
			promoIndex(promoEntry("eval/a/b", StatusImplemented, implPath)), []string{registryPath}, false},
		{"new passing entry with evidence", promoIndex(),
			promoIndex(promoEntry("eval/a/b", StatusPassing, implPath)), []string{registryPath, implPath}, true},
		{"new passing entry without evidence", promoIndex(),
			promoIndex(promoEntry("eval/a/b", StatusPassing, implPath)), []string{registryPath}, false},
		{"promotion with no files listed", promoIndex(promoEntry("eval/a/b", StatusPlanned)),
			promoIndex(promoEntry("eval/a/b", StatusPassing)), []string{registryPath, implPath}, false},
		{"promotion listing only the registry as its file", promoIndex(promoEntry("eval/a/b", StatusPlanned)),
			promoIndex(promoEntry("eval/a/b", StatusPassing, registryPath)), []string{registryPath}, false},
		{"promotion listing the registry and its file, file changed", promoIndex(promoEntry("eval/a/b", StatusPlanned)),
			promoIndex(promoEntry("eval/a/b", StatusPassing, registryPath, implPath)), []string{registryPath, implPath}, true},
		{"demotion is not a promotion", promoIndex(promoEntry("eval/a/b", StatusPassing, implPath)),
			promoIndex(promoEntry("eval/a/b", StatusPlanned)), []string{registryPath, implPath}, false},
		{"no status change", promoIndex(promoEntry("eval/a/b", StatusPassing, implPath)),
			promoIndex(promoEntry("eval/a/b", StatusPassing, implPath)), nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := CheckPromotion(c.base, c.head, c.changed)
			if c.ok {
				if len(got) != 0 {
					t.Fatalf("unexpected problems: %v", got)
				}
				return
			}
			if len(got) == 0 {
				t.Fatal("no problem reported")
			}
		})
	}
}

// TestCheckPromotionMessages pins what each refusal says.
func TestCheckPromotionMessages(t *testing.T) {
	base := promoIndex(promoEntry("eval/a/b", StatusPlanned))
	head := promoIndex(promoEntry("eval/a/b", StatusPassing, implPath))
	for _, c := range []struct {
		name    string
		changed []string
		want    string
	}{
		{"promotion-only diff", []string{registryPath}, "no file of eval/a/b changed"},
		{"registry not in the diff", []string{implPath}, "eval/index.json"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := CheckPromotion(base, head, c.changed)
			if len(got) == 0 || !strings.Contains(got[0].Error(), c.want) {
				t.Fatalf("problems = %v, want one mentioning %q", got, c.want)
			}
		})
	}
	if got := CheckPromotion(head, base, []string{registryPath}); len(got) == 0 || !strings.Contains(got[0].Error(), "backwards") {
		t.Fatalf("demotion problems = %v, want a backwards-status refusal", got)
	}
	if got := CheckPromotion(nil, head, nil); len(got) == 0 {
		t.Fatal("a nil index was accepted")
	}
}
