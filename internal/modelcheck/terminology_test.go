package modelcheck

import (
	"fmt"
	"strings"
	"testing"
)

// Eval eval/model/terminology-lint (TASK-0096). Every test name starts with
// TestTerminologyLint so the registered runner
// (-run TestTerminologyLint) executes all of them.
//
// Fixtures are embedded constants. Each negative fixture is a single edit of a
// clean one, and replaceOnce asserts that the edited text occurs exactly once.

const (
	findingPath   = "contexts/component-domain/GLOSSARY.md"
	signaturePath = "contexts/evidence-domain/GLOSSARY.md"
)

// testCatalog is a catalog holding just the terms the fixtures need, with the
// real "Not this" wording of the plan and the glossaries.
func testCatalog() *TermCatalog {
	return NewTermCatalog([]TermInfo{
		{Name: "Finding", Path: findingPath, Canonical: true, NotThis: `Not an "alert", "issue", or "vulnerability" in the abstract — a CVE is reference data.`},
		{Name: "Exception", Path: findingPath, Canonical: true, NotThis: "Not a suppression, mute, or ignore flag in a scanner or store."},
		{Name: "Receipt", Path: findingPath, Canonical: true, NotThis: "Not a log line and not a scan report."},
		{Name: "Snapshot", Path: findingPath, Canonical: true, NotThis: "Not a live query and not a database dump."},
		{Name: "Signature", Path: signaturePath, NotThis: "Not a hash, and not a checksum."},
		{Name: "Suppression", Path: "contexts/exception-domain/GLOSSARY.md", NotThis: "Not an exception."},
	})
}

const tsvHeader = "banned\tterm\tgrounding\n"

var tsvRows = []string{
	"alert\tFinding\tNot an \"alert\"",
	"mute\tException\tNot a suppression, mute, or ignore flag",
	"ignore flag\tException\tNot a suppression, mute, or ignore flag",
	"database dump\tSnapshot\tnot a database dump",
	"signing digest\tSignature\tNot a hash, and not a checksum",
	"signing hash\tSignature\tNot a hash, and not a checksum",
	"signing checksum\tSignature\tNot a hash, and not a checksum",
}

func cleanTSV() string { return tsvHeader + strings.Join(tsvRows, "\n") + "\n" }

func mustTable(t *testing.T) *TermTable {
	t.Helper()
	tb, err := ParseTermTable([]byte(cleanTSV()), testCatalog())
	if err != nil {
		t.Fatalf("the clean table was rejected: %v", err)
	}
	return tb
}

// ---- Go sources ----------------------------------------------------------

const goClean = `package gateway

type Finding struct{ ID string }

func CountFindings(findings []Finding) int { return len(findings) }
`

func messages(fs []TermFinding) string {
	var b strings.Builder
	for _, f := range fs {
		fmt.Fprintf(&b, "%s:%d: %s\n", f.File, f.Line, f.Message)
	}
	return b.String()
}

// The eval of record: violating and clean samples for each target kind.
func TestTerminologyLint(t *testing.T) {
	tb := mustTable(t)

	t.Run("clean Go sample passes and was really scanned", func(t *testing.T) {
		n, fs := LintGo("gateway/count.go", []byte(goClean), tb, nil)
		if len(fs) != 0 || n == 0 {
			t.Fatalf("scanned %d identifiers, findings: %s", n, messages(fs))
		}
	})
	t.Run("violating Go sample fails and names the term to use", func(t *testing.T) {
		bad := replaceOnce(t, goClean, "CountFindings", "CountAlerts")
		_, fs := LintGo("gateway/count.go", []byte(bad), tb, nil)
		if len(fs) != 1 {
			t.Fatalf("want exactly one finding for CountAlerts, got:\n%s", messages(fs))
		}
		f := fs[0]
		want := `identifier "CountAlerts" uses "alert"; use the glossary term "Finding" (` + findingPath + `)`
		if f.File != "gateway/count.go" || f.Line != 5 || f.Message != want {
			t.Fatalf("finding = %+v\nwant file gateway/count.go line 5 message %q", f, want)
		}
	})
	t.Run("the card's own example: AlertCount", func(t *testing.T) {
		bad := replaceOnce(t, goClean, "type Finding struct{ ID string }", "type AlertCount struct{ ID string }")
		bad = strings.ReplaceAll(bad, "[]Finding", "[]AlertCount")
		_, fs := LintGo("gateway/count.go", []byte(bad), tb, nil)
		if !strings.Contains(messages(fs), `identifier "AlertCount" uses "alert"; use the glossary term "Finding"`) {
			t.Fatalf("AlertCount was not refused with the glossary term: %s", messages(fs))
		}
	})

	const schemaClean = `{
  "$id": "https://example.invalid/finding.schema.json",
  "title": "Finding",
  "type": "object",
  "description": "An alert is only mentioned in this prose.",
  "properties": {
    "finding_id": {"type": "string"},
    "severity": {"enum": ["low", "high"]}
  },
  "required": ["finding_id"]
}
`
	t.Run("clean schema passes and was really scanned", func(t *testing.T) {
		n, fs := LintSchema("contracts/finding.schema.json", []byte(schemaClean), tb, nil)
		if len(fs) != 0 || n == 0 {
			t.Fatalf("scanned %d names, findings: %s", n, messages(fs))
		}
	})
	t.Run("violating schema property fails with the term to use", func(t *testing.T) {
		bad := replaceOnce(t, schemaClean, `"severity"`, `"alert_level"`)
		_, fs := LintSchema("contracts/finding.schema.json", []byte(bad), tb, nil)
		if len(fs) != 1 || fs[0].Line != 8 ||
			fs[0].Message != `schema name "alert_level" uses "alert"; use the glossary term "Finding" (`+findingPath+`)` {
			t.Fatalf("got %s", messages(fs))
		}
	})

	const eventsClean = "# event catalogue\nExceptionGranted\nFindingRecorded  a description that says alert is not scanned\n"
	t.Run("clean event catalogue passes and was really scanned", func(t *testing.T) {
		n, fs := LintEvents("contracts/events.txt", []byte(eventsClean), tb, nil)
		if len(fs) != 0 || n != 2 {
			t.Fatalf("scanned %d names, findings: %s", n, messages(fs))
		}
	})
	t.Run("violating event name fails with the term to use", func(t *testing.T) {
		bad := replaceOnce(t, eventsClean, "ExceptionGranted", "ExceptionMuted")
		_, fs := LintEvents("contracts/events.txt", []byte(bad), tb, nil)
		if len(fs) != 1 || fs[0].Line != 2 ||
			fs[0].Message != `event name "ExceptionMuted" uses "mute"; use the glossary term "Exception" (`+findingPath+`)` {
			t.Fatalf("got %s", messages(fs))
		}
	})

	t.Run("the allowlist covers ACL packages only", func(t *testing.T) {
		cfg := mustConfig(t, tb, allowCfg)
		bad := []byte(replaceOnce(t, goClean, "CountFindings", "CountAlerts"))
		if _, fs := LintGo("gateway/acl/trivy/count.go", bad, tb, cfg); len(fs) != 0 {
			t.Fatalf("refused inside the ACL package the entry covers: %s", messages(fs))
		}
		if _, fs := LintGo("gateway/count.go", bad, tb, cfg); len(fs) != 1 {
			t.Fatalf("the same identifier outside the ACL package must be refused: %s", messages(fs))
		}
		if _, err := ParseTermConfig([]byte(replaceOnce(t, allowCfg, `"gateway/acl/trivy"`, `"gateway/trivy"`))); err == nil {
			t.Fatal("an allowlist entry outside an ACL package was accepted")
		}
	})

	t.Run("not configured reports SKIP, never PASS", func(t *testing.T) {
		out := RunTerminologyLint(t.TempDir(), "eval/model/terminology-lint/config.json", func() (*TermCatalog, error) { return testCatalog(), nil })
		if out.Status != TermSkip || !strings.Contains(out.Reason, "configuration") {
			t.Fatalf("outcome = %+v, want SKIP naming the missing configuration", out)
		}
	})
}

// ---- matching ------------------------------------------------------------

func TestTerminologyLintFragments(t *testing.T) {
	cases := map[string]string{
		"AlertCount":    "alert count",
		"alertCount":    "alert count",
		"ALERT_COUNT":   "alert count",
		"alert_count":   "alert count",
		"alert-count":   "alert count",
		"HTTPServer":    "http server",
		"XMLHTTPAlert":  "xmlhttp alert",
		"Alert2":        "alert 2",
		"alert2Count":   "alert 2 count",
		"SigningDigest": "signing digest",
		"a.b/c d":       "a b c d",
		"__x__":         "x",
		"Ünïcode":       "ünïcode",
		"":              "",
	}
	for in, want := range cases {
		if got := strings.Join(SplitFragments(in), " "); got != want {
			t.Errorf("SplitFragments(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTerminologyLintMatching(t *testing.T) {
	tb := mustTable(t)
	banned := map[string]string{ // identifier -> banned key
		"AlertCount": "alert", "alertCount": "alert", "ALERT_COUNT": "alert", "alert_count": "alert", "alert-count": "alert",
		"Alerts": "alert", "Alerting": "alert", "AlertedUsers": "alert", "HTTPAlert": "alert", "SendAlert2": "alert", "alert": "alert",
		"MuteRule": "mute", "muted_until": "mute", "Muting": "mute", "Mutes": "mute",
		"IgnoreFlag": "ignore flag", "ignore_flags": "ignore flag", "ignoredFlag": "ignore flag", "IGNORE_FLAG": "ignore flag",
		"DatabaseDump": "database dump", "database_dumps": "database dump",
		"SigningDigest": "signing digest", "signing_hash": "signing hash", "SigningChecksums": "signing checksum",
		"SIGNING_DIGEST": "signing digest", "XMLSigningDigest": "signing digest",
	}
	for id, key := range banned {
		rows := tb.Check(id)
		if len(rows) != 1 || rows[0].Key() != key {
			t.Errorf("Check(%q) = %v, want exactly the row %q", id, rows, key)
		}
	}
	clean := []string{
		"Findings", "FindingCount", "finding", "Exception", "ExceptionBudget", "Snapshot", "Signature", "Receipt",
		"Mutex", "mutexLock", "MutexGuard", // mute is not a prefix match: Mutex is another word
		"Alertness", "Salert", "Palerts", // whole fragments only
		"Ignore", "IgnoreErrors", "FlagIgnore", "Flag", // only the phrase "ignore flag" is banned
		"Database", "Dump", "DumpDatabase", "DatabaseBackupDump",
		"SigningService", "SigningKey", "Signing", "SignDigest", "SignedHash", "DigestSigning", // verb forms and the Signing Service are fine
		"SigningServiceDigest", "SigningAndDigest", // not adjacent fragments
	}
	for _, id := range clean {
		if rows := tb.Check(id); len(rows) != 0 {
			t.Errorf("Check(%q) wrongly matched %v", id, rows)
		}
	}
	t.Run("one identifier can match two rows", func(t *testing.T) {
		if rows := tb.Check("AlertMuteFlag"); len(rows) != 2 {
			t.Fatalf("AlertMuteFlag matched %v, want alert and mute", rows)
		}
	})
	t.Run("a banned word that is not a canonical term cannot hide a canonical one", func(t *testing.T) {
		// finding is a canonical term, so it is not in the table and Findings is clean (above); the
		// plural-prefix case the other way round: alert must flag its own inflection Alerting.
		if rows := tb.Check("Alerting"); len(rows) != 1 {
			t.Fatalf("Alerting not matched: %v", rows)
		}
	})
}

// ---- the table -----------------------------------------------------------

func TestTerminologyLintTable(t *testing.T) {
	cat := testCatalog()
	t.Run("the clean table parses; rows carry term, quote and glossary path", func(t *testing.T) {
		tb := mustTable(t)
		if len(tb.Rows) != len(tsvRows) {
			t.Fatalf("the clean table parsed to %d rows, want %d", len(tb.Rows), len(tsvRows))
		}
		r := tb.Rows[0]
		if r.Key() != "alert" || r.Term != "Finding" || r.TermPath != findingPath || r.Quote != `Not an "alert"` {
			t.Fatalf("row 0 = %+v", r)
		}
	})
	t.Run("CRLF line endings and comment lines are accepted", func(t *testing.T) {
		src := strings.ReplaceAll("# a comment\n"+cleanTSV(), "\n", "\r\n")
		if _, err := ParseTermTable([]byte(src), cat); err == nil {
			t.Fatal("a comment before the header was accepted: the header must be the first line")
		}
		src = strings.ReplaceAll(tsvHeader+"# a comment\n"+strings.Join(tsvRows, "\n")+"\n", "\n", "\r\n")
		if _, err := ParseTermTable([]byte(src), cat); err != nil {
			t.Fatalf("CRLF or comment refused: %v", err)
		}
	})
	bad := []struct{ name, tsv, want string }{
		{"empty file", "", "header"},
		{"header only", tsvHeader, "no rows"},
		{"header changed", replaceOnce(t, cleanTSV(), "banned\tterm\tgrounding", "word\tterm\tgrounding"), "header"},
		{"byte-order mark", "\ufeff" + cleanTSV(), "header"},
		{"row with two fields", replaceOnce(t, cleanTSV(), "alert\tFinding\tNot an \"alert\"", "alert\tFinding"), "3 tab-separated fields"},
		{"row with four fields", replaceOnce(t, cleanTSV(), "alert\tFinding\tNot an \"alert\"", "alert\tFinding\tNot an \"alert\"\textra"), "3 tab-separated fields"},
		{"empty banned word", replaceOnce(t, cleanTSV(), "alert\tFinding", "\tFinding"), "banned word is empty"},
		{"empty term", replaceOnce(t, cleanTSV(), "alert\tFinding\t", "alert\t\t"), "term is empty"},
		{"empty grounding", replaceOnce(t, cleanTSV(), "database dump\tSnapshot\tnot a database dump", "database dump\tSnapshot\t"), "grounding is empty"},
		{"duplicate banned word", replaceOnce(t, cleanTSV(), "mute\tException", "alert\tFinding\tNot an \"alert\"\nmute\tException"), "listed twice"},
		{"duplicate through inflection spelling", replaceOnce(t, cleanTSV(), "ignore flag\tException", "alert \tFinding\tNot an \"alert\"\nignore flag\tException"), "listed twice"},
		{"term not in the glossaries", replaceOnce(t, cleanTSV(), "alert\tFinding", "alert\tFindings"), "not defined in any glossary"},
		{"banned word is a canonical term", replaceOnce(t, cleanTSV(), "alert\tFinding\tNot an \"alert\"", "finding\tFinding\tNot an \"alert\""), "is itself a glossary term"},
		{"banned word is the plural of a canonical term", replaceOnce(t, cleanTSV(), "alert\tFinding\tNot an \"alert\"", "findings\tFinding\tNot an \"alert\""), "is itself a glossary term"},
		{"banned word is a defined context term", replaceOnce(t, cleanTSV(), "mute\tException\tNot a suppression, mute, or ignore flag", "suppression\tException\tNot a suppression, mute, or ignore flag"), "is itself a glossary term"},
		{"banned phrase is a multi-word canonical term", replaceOnce(t, cleanTSV(), "database dump\tSnapshot\tnot a database dump", "signature\tSnapshot\tnot a database dump"), "is itself a glossary term"},
		{"grounding not in the term's Not-this cell", replaceOnce(t, cleanTSV(), "mute\tException\tNot a suppression, mute, or ignore flag", "mute\tException\tNot an alert"), "not in the \"Not this\" cell of Exception"},
		{"grounding from another term's cell", replaceOnce(t, cleanTSV(), "database dump\tSnapshot\tnot a database dump", "database dump\tReceipt\tnot a database dump"), "not in the \"Not this\" cell of Receipt"},
		{"upper-case banned word", replaceOnce(t, cleanTSV(), "alert\tFinding", "Alert\tFinding"), "lower-case letters, digits and single spaces"},
		{"punctuation in the banned word", replaceOnce(t, cleanTSV(), "alert\tFinding", "alert!\tFinding"), "lower-case letters, digits and single spaces"},
		{"double space in a phrase", replaceOnce(t, cleanTSV(), "ignore flag\tException", "ignore  flag\tException"), "lower-case letters, digits and single spaces"},
		{"five-word phrase", replaceOnce(t, cleanTSV(), "database dump\tSnapshot\tnot a database dump", "a b c d e\tSnapshot\tnot a database dump"), "at most four words"},
	}
	for _, c := range bad {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseTermTable([]byte(c.tsv), cat)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want an error containing %q, got %v", c.want, err)
			}
		})
	}
	t.Run("every defect is reported, not only the first", func(t *testing.T) {
		src := replaceOnce(t, cleanTSV(), "alert\tFinding", "Alert\tFindings")
		src = replaceOnce(t, src, "mute\tException\tNot a suppression, mute, or ignore flag", "mute\tException\tNot an alert")
		_, err := ParseTermTable([]byte(src), cat)
		if err == nil || !strings.Contains(err.Error(), "lower-case") || !strings.Contains(err.Error(), "not in the \"Not this\"") {
			t.Fatalf("got %v", err)
		}
	})
}

// ---- configuration and the allowlist --------------------------------------

const allowCfg = `{
  "version": 1,
  "table": "contexts/terminology.tsv",
  "roots": ["kernel", "gateway"],
  "exclude": [{"path": "gateway/tools", "reason": "build-lane helpers, not platform code"}],
  "eventCatalogues": ["contracts/events.txt"],
  "allowlist": [{"path": "gateway/acl/trivy", "words": ["alert"], "reason": "the upstream report type is named Alert"}]
}
`

func mustConfig(t *testing.T, tb *TermTable, src string) *TermConfig {
	t.Helper()
	c, err := ParseTermConfig([]byte(src))
	if err != nil {
		t.Fatalf("clean config rejected: %v", err)
	}
	if err := c.CheckAgainst(tb); err != nil {
		t.Fatalf("clean config rejected against the table: %v", err)
	}
	if c.Table != "contexts/terminology.tsv" || len(c.Roots) != 2 || len(c.Allowlist) != 1 || c.Allowlist[0].Words[0] != "alert" {
		t.Fatalf("config not read: %+v", c)
	}
	return c
}

func TestTerminologyLintConfig(t *testing.T) {
	tb := mustTable(t)
	mustConfig(t, tb, allowCfg)
	bad := []struct{ name, cfg, want string }{
		{"malformed JSON", `{"version": 1,`, "config"},
		{"trailing data", allowCfg + `{}`, "trailing"},
		{"unknown field", replaceOnce(t, allowCfg, `"version": 1,`, `"version": 1, "sneaky": true,`), "unknown field"},
		{"wrong version", replaceOnce(t, allowCfg, `"version": 1`, `"version": 2`), "version"},
		{"empty table path", replaceOnce(t, allowCfg, `"table": "contexts/terminology.tsv"`, `"table": ""`), "table"},
		{"table path escapes the repository", replaceOnce(t, allowCfg, `"contexts/terminology.tsv"`, `"../terminology.tsv"`), "table"},
		{"absolute table path", replaceOnce(t, allowCfg, `"contexts/terminology.tsv"`, `"/etc/terminology.tsv"`), "table"},
		{"no roots", replaceOnce(t, allowCfg, `"roots": ["kernel", "gateway"]`, `"roots": []`), "roots"},
		{"root with dotdot", replaceOnce(t, allowCfg, `"kernel"`, `"../kernel"`), "root"},
		{"absolute root", replaceOnce(t, allowCfg, `"kernel"`, `"/kernel"`), "root"},
		{"unclean root", replaceOnce(t, allowCfg, `"kernel"`, `"kernel/"`), "root"},
		{"backslash root", replaceOnce(t, allowCfg, `"kernel"`, `"ker\\nel"`), "root"},
		{"duplicate root", replaceOnce(t, allowCfg, `"gateway"]`, `"kernel"]`), "listed twice"},
		{"exclude without reason", replaceOnce(t, allowCfg, `"reason": "build-lane helpers, not platform code"`, `"reason": ""`), "exclude"},
		{"exclude path unclean", replaceOnce(t, allowCfg, `"gateway/tools"`, `"gateway/../tools"`), "exclude"},
		{"allowlist entry on a non-ACL directory", replaceOnce(t, allowCfg, `"gateway/acl/trivy"`, `"gateway/trivy"`), "not an ACL package"},
		{"allowlist entry on a whole root", replaceOnce(t, allowCfg, `"gateway/acl/trivy"`, `"gateway"`), "not an ACL package"},
		{"allowlist entry on a file named like acl", replaceOnce(t, allowCfg, `"gateway/acl/trivy"`, `"gateway/acl.go"`), "not an ACL package"},
		{"allowlist entry on an element that only contains acl", replaceOnce(t, allowCfg, `"gateway/acl/trivy"`, `"gateway/aclx/trivy"`), "not an ACL package"},
		{"allowlist entry with a dotdot", replaceOnce(t, allowCfg, `"gateway/acl/trivy"`, `"gateway/acl/../x"`), "not an ACL package"},
		{"allowlist entry that is absolute", replaceOnce(t, allowCfg, `"gateway/acl/trivy"`, `"/gateway/acl/trivy"`), "not an ACL package"},
		{"allowlist entry with a trailing slash", replaceOnce(t, allowCfg, `"gateway/acl/trivy"`, `"gateway/acl/trivy/"`), "not an ACL package"},
		{"allowlist entry without words", replaceOnce(t, allowCfg, `"words": ["alert"]`, `"words": []`), "words"},
		{"allowlist entry without a reason", replaceOnce(t, allowCfg, `"reason": "the upstream report type is named Alert"`, `"reason": ""`), "reason"},
		{"allowlist entry with a placeholder reason", replaceOnce(t, allowCfg, `"the upstream report type is named Alert"`, `"TODO"`), "reason"},
		{"duplicate allowlist entry", replaceOnce(t, allowCfg, `"allowlist": [`, `"allowlist": [{"path": "gateway/acl/trivy", "words": ["alert"], "reason": "second entry for the same path and word"}, `), "listed twice"},
	}
	for _, c := range bad {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseTermConfig([]byte(c.cfg))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want an error containing %q, got %v", c.want, err)
			}
		})
	}
	t.Run("an allowlisted word the table does not ban is a configuration error", func(t *testing.T) {
		c, err := ParseTermConfig([]byte(replaceOnce(t, allowCfg, `"words": ["alert"]`, `"words": ["finding"]`)))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.CheckAgainst(tb); err == nil || !strings.Contains(err.Error(), `"finding"`) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("IsACLPath", func(t *testing.T) {
		for p, want := range map[string]bool{
			"gateway/acl": true, "acl": true, "a/acl/b/c": true, "gateway/acl/trivy": true,
			"": false, "gateway": false, "gateway/acls": false, "gateway/acl.go": false, "gateway/Acl": false,
			"/gateway/acl": false, "gateway/acl/": false, "gateway//acl": false, "gateway/./acl": false, "gateway/acl/..": false, `gateway\acl`: false,
		} {
			if got := IsACLPath(p); got != want {
				t.Errorf("IsACLPath(%q) = %v, want %v", p, got, want)
			}
		}
	})
}

func TestTerminologyLintAllowlist(t *testing.T) {
	tb := mustTable(t)
	cfg := mustConfig(t, tb, allowCfg)
	two := replaceOnce(t, goClean, "CountFindings", "CountAlertsMuted") // alert and mute in one identifier
	cases := []struct {
		name, path string
		want       int
	}{
		{"inside the covered ACL package: the allowlisted word only", "gateway/acl/trivy/x.go", 1}, // mute still refused
		{"in a sub-package of the covered ACL package", "gateway/acl/trivy/deep/x.go", 1},
		{"a sibling ACL package is not covered", "gateway/acl/grype/x.go", 2},
		{"a prefix that is not a path element is not covered", "gateway/acl/trivy2/x.go", 2},
		{"outside any ACL package", "gateway/x.go", 2},
		{"another root", "kernel/x.go", 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, fs := LintGo(c.path, []byte(two), tb, cfg)
			if len(fs) != c.want {
				t.Fatalf("%d findings, want %d:\n%s", len(fs), c.want, messages(fs))
			}
			if c.want == 1 && !strings.Contains(fs[0].Message, `uses "mute"`) {
				t.Fatalf("the exempted word must be the allowlisted one only: %s", messages(fs))
			}
		})
	}
	t.Run("the allowlist applies to schemas and event catalogues in the package too", func(t *testing.T) {
		_, fs := LintSchema("gateway/acl/trivy/r.schema.json", []byte(`{"properties":{"alert_id":{}}}`), tb, cfg)
		if len(fs) != 0 {
			t.Fatalf("%s", messages(fs))
		}
		_, fs = LintSchema("gateway/r.schema.json", []byte(`{"properties":{"alert_id":{}}}`), tb, cfg)
		if len(fs) != 1 {
			t.Fatalf("%s", messages(fs))
		}
		_, fs = LintEvents("gateway/acl/trivy/events.txt", []byte("AlertRaised\n"), tb, cfg)
		if len(fs) != 0 {
			t.Fatalf("%s", messages(fs))
		}
	})
}

// ---- Go declarations --------------------------------------------------------

func TestTerminologyLintGoDeclarations(t *testing.T) {
	tb := mustTable(t)
	flagged := map[string]string{
		"type":                   "type AlertBox struct{}",
		"struct field":           "type T struct{ MuteFlag bool }",
		"function":               "func AlertAll() {}",
		"method":                 "func (T) MuteAll() {}",
		"parameter":              "func F(alertCount int) {}",
		"named result":           "func F() (muted bool) { return }",
		"package var":            "var DatabaseDump int",
		"const":                  "const IgnoreFlag = 1",
		"short variable":         "func F() { alerts := 1; _ = alerts }",
		"range variable":         "func F() { for alertIdx := range []int{1} { _ = alertIdx } }",
		"type switch binding":    "func F(x any) { switch muted := x.(type) { default: _ = muted } }",
		"label":                  "func F() { alertLoop: for { break alertLoop } }",
		"interface method":       "type I interface{ SigningDigest() }",
		"function literal param": "func F() { f := func(muteMe int) {}; _ = f }",
		"local var":              "func F() { var mutedLocal int; _ = mutedLocal }",
		"local type":             "func F() { type alertRow struct{}; _ = alertRow{} }",
		"import alias":           `import alert "fmt"`,
		"generic type parameter": "func F[AlertT any]() {}",
	}
	for name, decl := range flagged {
		t.Run("flagged: "+name, func(t *testing.T) {
			src := "package p\n\n" + decl + "\n"
			n, fs := LintGo("kernel/x.go", []byte(src), tb, nil)
			if len(fs) != 1 || fs[0].Line != 3 || n == 0 {
				t.Fatalf("scanned %d, findings: %s", n, messages(fs))
			}
		})
	}
	t.Run("the package clause is checked", func(t *testing.T) {
		_, fs := LintGo("kernel/x.go", []byte("package alerts\n"), tb, nil)
		if len(fs) != 1 || !strings.Contains(fs[0].Message, `uses "alert"`) {
			t.Fatalf("%s", messages(fs))
		}
	})
	notFlagged := map[string]string{
		"comment":             "// AlertCount and mute and DatabaseDump in a comment\nfunc F() {}",
		"doc comment":         "/* alertCount */\nfunc F() {}",
		"string literal":      `var S = "AlertCount"`,
		"raw string":          "var S = `MuteAll`",
		"struct tag":          "type T struct{ ID string `json:\"alert\"` }",
		"selector use":        "func F() { _ = sarif.AlertCount }",
		"call use":            "func F() { sarif.Alerts(1) }",
		"use of a variable":   "func F(x int) { _ = x + alertCount }",
		"import path":         `import "example.com/alert/client"`,
		"canonical term name": "type Finding struct{ Exception string }",
		"clean phrase":        "func SigningServiceKey() {}",
	}
	for name, decl := range notFlagged {
		t.Run("not flagged: "+name, func(t *testing.T) {
			src := "package p\n\n" + decl + "\n"
			if _, fs := LintGo("kernel/x.go", []byte(src), tb, nil); len(fs) != 0 {
				t.Fatalf("%s", messages(fs))
			}
		})
	}
	t.Run("identifiers counted: main, init, blank and the package name do not count", func(t *testing.T) {
		for src, want := range map[string]int{
			"package main\n\nfunc main() {}\n":           0,
			"package p\n\nfunc init() {}\n\nvar _ = 1\n": 0,
			"package p\n":               0,
			"package p\n\ntype T int\n": 1,
			"package p\n\nfunc F(a, b int) (c int) { return }\n": 4,
			"package p\n\nfunc main() { x := 1; _ = x }\n":       1,
		} {
			if n, fs := LintGo("kernel/x.go", []byte(src), tb, nil); n != want || len(fs) != 0 {
				t.Errorf("%q: counted %d (want %d), findings %s", src, n, want, messages(fs))
			}
		}
	})
	t.Run("unparsable Go is a finding, not a skip", func(t *testing.T) {
		n, fs := LintGo("kernel/x.go", []byte("package p\n\nfunc (\n"), tb, nil)
		if len(fs) != 1 || !strings.Contains(fs[0].Message, "unparsable Go") || fs[0].File != "kernel/x.go" {
			t.Fatalf("scanned %d, findings %s", n, messages(fs))
		}
	})
	t.Run("an empty or package-less file is a finding", func(t *testing.T) {
		for _, src := range []string{"", "var x = 1\n"} {
			if _, fs := LintGo("kernel/x.go", []byte(src), tb, nil); len(fs) != 1 {
				t.Errorf("%q: %s", src, messages(fs))
			}
		}
	})
}

// ---- contract schemas and event catalogues ----------------------------------

func TestTerminologyLintSchemaNames(t *testing.T) {
	tb := mustTable(t)
	const base = `{
  "title": "Finding",
  "properties": {
    "finding_id": {"type": "string", "const": "fixed"},
    "severity": {"enum": ["low", "high"]}
  },
  "$defs": {
    "Producer": {"type": "object", "properties": {"name": {}}}
  },
  "required": ["finding_id"]
}
`
	if n, fs := LintSchema("c/x.schema.json", []byte(base), tb, nil); len(fs) != 0 || n < 8 {
		t.Fatalf("clean schema: scanned %d, %s", n, messages(fs))
	}
	flagged := []struct{ name, old, new string }{
		{"property name", `"severity"`, `"alert_level"`},
		{"nested property name", `"name": {}`, `"muted_by": {}`},
		{"definition name", `"Producer"`, `"MuteList"`},
		{"required entry", `"required": ["finding_id"]`, `"required": ["alert_id"]`},
		{"enum value", `"high"`, `"alerted"`},
		{"const value", `"fixed"`, `"database_dump"`},
		{"title", `"title": "Finding"`, `"title": "AlertEnvelope"`},
	}
	for _, c := range flagged {
		t.Run(c.name, func(t *testing.T) {
			_, fs := LintSchema("c/x.schema.json", []byte(replaceOnce(t, base, c.old, c.new)), tb, nil)
			if len(fs) != 1 {
				t.Fatalf("%s", messages(fs))
			}
		})
	}
	t.Run("description, $id and unrelated string values are prose, not names", func(t *testing.T) {
		src := `{"$id": "https://example.invalid/alert", "description": "an alert mutes", "type": "object", "examples": ["alert"], "properties": {"a": {"description": "mute"}}}`
		if _, fs := LintSchema("c/x.schema.json", []byte(src), tb, nil); len(fs) != 0 {
			t.Fatalf("%s", messages(fs))
		}
	})
	t.Run("a property literally named properties is a name, not a keyword", func(t *testing.T) {
		src := `{"properties": {"properties": {"properties": {"alert_x": {}}}}}`
		if _, fs := LintSchema("c/x.schema.json", []byte(src), tb, nil); len(fs) != 1 {
			t.Fatalf("%s", messages(fs))
		}
	})
	t.Run("line numbers follow the file", func(t *testing.T) {
		_, fs := LintSchema("c/x.schema.json", []byte(replaceOnce(t, base, `"Producer"`, `"MuteList"`)), tb, nil)
		if len(fs) != 1 || fs[0].Line != 8 {
			t.Fatalf("%s", messages(fs))
		}
	})
	t.Run("malformed JSON is a finding", func(t *testing.T) {
		for _, src := range []string{"{", `{"a":}`, "", "[1,2", `{"a": 1} trailing`} {
			if _, fs := LintSchema("c/x.schema.json", []byte(src), tb, nil); len(fs) != 1 || !strings.Contains(fs[0].Message, "malformed JSON") {
				t.Errorf("%q: %s", src, messages(fs))
			}
		}
	})
}

func TestTerminologyLintEventNames(t *testing.T) {
	tb := mustTable(t)
	src := "# header comment\n\nExceptionGranted\n  FindingRecorded\tdescription\nSnapshotAssembled # trailing\n"
	n, fs := LintEvents("c/events.txt", []byte(src), tb, nil)
	if len(fs) != 0 || n != 3 {
		t.Fatalf("scanned %d, %s", n, messages(fs))
	}
	_, fs = LintEvents("c/events.txt", []byte(replaceOnce(t, src, "SnapshotAssembled", "DatabaseDumpTaken")), tb, nil)
	if len(fs) != 1 || fs[0].Line != 5 || !strings.Contains(fs[0].Message, `use the glossary term "Snapshot"`) {
		t.Fatalf("%s", messages(fs))
	}
	_, fs = LintEvents("c/events.txt", []byte(replaceOnce(t, src, "ExceptionGranted", "alert.raised")), tb, nil)
	if len(fs) != 1 || fs[0].Line != 3 {
		t.Fatalf("dotted event names: %s", messages(fs))
	}
}

// Rows that overlap by inflection are one row written twice.
func TestTerminologyLintTableOverlappingRows(t *testing.T) {
	for _, extra := range []string{
		"alerts\tFinding\tNot an \"alert\"",
		"alerted\tFinding\tNot an \"alert\"",
		"ignored flags\tException\tNot a suppression, mute, or ignore flag",
		"muting\tException\tNot a suppression, mute, or ignore flag",
	} {
		t.Run(extra[:strings.Index(extra, "\t")], func(t *testing.T) {
			_, err := ParseTermTable([]byte(cleanTSV()+extra+"\n"), testCatalog())
			if err == nil || !strings.Contains(err.Error(), "overlaps") {
				t.Fatalf("want an overlap error, got %v", err)
			}
		})
	}
	t.Run("different phrases that share one word do not overlap", func(t *testing.T) {
		for _, extra := range []string{"alert flag\tFinding\tNot an \"alert\"", "dump database\tSnapshot\tnot a database dump"} {
			if _, err := ParseTermTable([]byte(cleanTSV()+extra+"\n"), testCatalog()); err != nil {
				t.Errorf("%q: %v", extra, err)
			}
		}
	})
}

// Added after mutation testing showed that two ACL-only guards were untested:
// the "acl" element name is the only accepted spelling, and the matcher itself
// re-checks the path even for a configuration built without ParseTermConfig.
func TestTerminologyLintACLOnlyIsEnforcedByTheMatcher(t *testing.T) {
	for _, p := range []string{"gateway/adapter", "gateway/adapters", "gateway/anticorruption", "gateway/acl-trivy", "gateway/anti-corruption-layer"} {
		if IsACLPath(p) {
			t.Errorf("IsACLPath(%q) = true, want false", p)
		}
	}
	tb := mustTable(t)
	rows := tb.Check("alert")
	if len(rows) != 1 {
		t.Fatalf("want one banned row for alert, got %d", len(rows))
	}
	hand := &TermConfig{Allowlist: []AllowEntry{{Path: "gateway/trivy", Words: []string{"alert"}, Reason: "hand-built entry that bypasses ParseTermConfig"}}}
	if hand.allowed("gateway/trivy/x.go", rows[0]) {
		t.Fatal("a non-ACL allowlist entry was honoured by the matcher")
	}
	acl := &TermConfig{Allowlist: []AllowEntry{{Path: "gateway/acl/trivy", Words: []string{"alert"}, Reason: "upstream type name"}}}
	if !acl.allowed("gateway/acl/trivy/x.go", rows[0]) {
		t.Fatal("an ACL allowlist entry was not honoured")
	}
}
