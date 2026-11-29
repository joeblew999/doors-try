package edge

import (
	"slices"
	"testing"
)

// TestRoutes checks a hostname is added before the 404 route, replaced when it is there, and taken out again.
func TestRoutes(t *testing.T) {
	routes := With(nil, "doors-try-a", "a.example.com")
	routes = With(routes, "doors-try-b", "b.example.com")
	routes = With(routes, "doors-try-a2", "a.example.com") // the same hostname, another app
	want := []Route{{"b.example.com", "http://doors-try-b.internal:8080"}, {"a.example.com", "http://doors-try-a2.internal:8080"}, NotFound}
	if !slices.Equal(routes, want) {
		t.Fatalf("got %v, want %v", routes, want)
	}
	if got := Hostnames(routes); !slices.Equal(got, []string{"a.example.com", "b.example.com"}) {
		t.Fatalf("hostnames: %v", got)
	}
	if got := Without(routes, "b.example.com"); len(got) != 2 || got[0].Hostname != "a.example.com" || got[1] != NotFound {
		t.Fatalf("without b: %v", got)
	}
}

// TestMerge checks our rule is added beside someone else's, left alone when it already says the same, updated when
// the hostnames change, and removed when there are none, and that the other rule is never touched.
func TestMerge(t *testing.T) {
	k := Kinds[1]
	other := Rule{"ref": "someone_elses", "expression": "true", "action": "set_config"}
	one := k.Want([]string{"a.example.com"})

	rules, changed := k.Merge([]Rule{other}, one)
	if !changed || len(rules) != 2 || rules[0]["ref"] != "someone_elses" || rules[1]["expression"] != `http.host in {"a.example.com"}` {
		t.Fatalf("add: changed=%v %v", changed, rules)
	}

	stored := Rule{"id": "abc", "version": "3", "last_updated": "now"} // as Cloudflare gives it back, with its own fields
	for key, v := range one {
		stored[key] = v
	}
	stored["action_parameters"] = map[string]any{"rocket_loader": false, "email_obfuscation": false}
	if _, changed := k.Merge([]Rule{other, stored}, one); changed {
		t.Fatal("the same rule should not count as a change")
	}

	rules, changed = k.Merge([]Rule{other, stored}, k.Want([]string{"a.example.com", "b.example.com"}))
	if !changed || rules[1]["id"] != "abc" || rules[1]["expression"] != `http.host in {"a.example.com" "b.example.com"}` {
		t.Fatalf("update: changed=%v %v", changed, rules)
	}

	rules, changed = k.Merge([]Rule{other, stored}, k.Want(nil))
	if !changed || len(rules) != 1 || rules[0]["ref"] != "someone_elses" {
		t.Fatalf("remove: changed=%v %v", changed, rules)
	}
	if c := Clean([]Rule{stored}); c[0]["version"] != nil || c[0]["id"] != "abc" {
		t.Fatalf("clean: %v", c)
	}
}
