// Package edge works out what Cloudflare should hold for the deployed apps: the tunnel's routes, and the three rules
// that follow from them. It only computes: package cf talks to Cloudflare. The tunnel's routes are the one record of
// which hostname is which app; nothing is kept on this machine.
package edge

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Route is one entry of the tunnel's routes: a hostname and the service that answers for it. The last entry has no
// hostname and answers everything else.
type Route struct {
	Hostname string `json:"hostname,omitempty"`
	Service  string `json:"service"`
}

// NotFound is the last route: anything the tunnel has no hostname for gets a 404.
var NotFound = Route{Service: "http_status:404"}

// Service is where the tunnel reaches an app: its address on Fly's private network, and the name `mise run up` gives
// its container here.
func Service(app string) string { return "http://" + app + ".internal:8080" }

// With is routes with hostname going to app, and the 404 route last.
func With(routes []Route, app, hostname string) []Route {
	out := Without(routes, hostname)
	out = append(out[:len(out)-1], Route{Hostname: hostname, Service: Service(app)}, NotFound)
	return out
}

// Without is routes without hostname, and the 404 route last.
func Without(routes []Route, hostname string) []Route {
	var out []Route
	for _, r := range routes {
		if r.Hostname != "" && r.Hostname != hostname {
			out = append(out, r)
		}
	}
	return append(out, NotFound)
}

// Hostnames is the hostnames the routes are for, sorted.
func Hostnames(routes []Route) []string {
	var hosts []string
	for _, r := range routes {
		if r.Hostname != "" {
			hosts = append(hosts, r.Hostname)
		}
	}
	sort.Strings(hosts)
	return hosts
}

// Rule is one rule of a domain's rule set, as Cloudflare's API has it. Only the fields set here are written; a rule
// that isn't ours is passed through untouched.
type Rule map[string]any

// Kind is one kind of rule set a domain has (a phase, in Cloudflare's words), and the rule this repo keeps in it.
type Kind struct {
	Phase string
	Ref   string // our rule's name in the set: how it is found again
	What  string // for people
	rule  func(hosts string) Rule
}

// staticFiles is the file endings Cloudflare caches by default.
const staticFiles = `{"js" "css" "png" "jpg" "jpeg" "gif" "webp" "avif" "svg" "ico" "woff" "woff2" "ttf"}`

// Kinds is the three rules, each for the apps' hostnames only (docs/deploy.md says why each is there).
var Kinds = []Kind{
	{
		Phase: "http_response_cache_settings", Ref: "doors_try_static_no_cookie", What: "static files cached (no session cookie on them)",
		rule: func(hosts string) Rule {
			return Rule{
				"description": "doors-try: no session cookie on static files, so they can be cached",
				"expression":  "http.host in " + hosts + " and http.request.uri.path.extension in " + staticFiles,
				"action":      "set_cache_settings", "action_parameters": map[string]any{"strip_set_cookie": true},
			}
		},
	},
	{
		Phase: "http_config_settings", Ref: "doors_try_no_script_injection", What: "no script injection (Rocket Loader, email obfuscation)",
		rule: func(hosts string) Rule {
			return Rule{
				"description": "doors-try: no Rocket Loader or email obfuscation on Doors apps",
				"expression":  "http.host in " + hosts,
				"action":      "set_config", "action_parameters": map[string]any{"rocket_loader": false, "email_obfuscation": false},
			}
		},
	},
	{
		Phase: "http_ratelimit", Ref: "doors_try_flood", What: "a flood limit: 300 requests in 10 seconds from one address",
		rule: func(hosts string) Rule {
			return Rule{
				"description": "doors-try: at most 300 requests in 10 seconds from one address",
				"expression":  "http.host in " + hosts,
				"action":      "block",
				"ratelimit": map[string]any{
					"characteristics": []string{"cf.colo.id", "ip.src"}, "period": 10, "requests_per_period": 300, "mitigation_timeout": 10,
				},
			}
		},
	},
}

// Want is the rule the set should hold for these hostnames, or nil when there are none.
func (k Kind) Want(hostnames []string) Rule {
	if len(hostnames) == 0 {
		return nil
	}
	quoted := make([]string, len(hostnames))
	for i, h := range hostnames {
		quoted[i] = fmt.Sprintf("%q", h)
	}
	r := k.rule("{" + strings.Join(quoted, " ") + "}")
	r["ref"], r["enabled"] = k.Ref, true
	return r
}

// Merge is the domain's rules of this kind with ours as want: replaced where it is, added if it isn't, removed when
// want is nil. Every other rule is kept as it is, in its place. changed says whether anything differs.
func (k Kind) Merge(rules []Rule, want Rule) (out []Rule, changed bool) {
	found := false
	for _, r := range rules {
		if r["ref"] != k.Ref {
			out = append(out, r)
			continue
		}
		found = true
		if want == nil {
			changed = true
			continue
		}
		if !same(r, want) {
			changed = true
		}
		merged := Rule{}
		for key, v := range want {
			merged[key] = v
		}
		if id, ok := r["id"]; ok {
			merged["id"] = id
		}
		out = append(out, merged)
	}
	if !found && want != nil {
		out, changed = append(out, want), true
	}
	return out, changed
}

// same reports whether the rule Cloudflare has says what want says, in the fields want sets.
func same(have, want Rule) bool {
	for key, w := range want {
		a, _ := json.Marshal(w)
		b, _ := json.Marshal(have[key])
		var x, y any
		_ = json.Unmarshal(a, &x)
		_ = json.Unmarshal(b, &y)
		if !subset(x, y) {
			return false
		}
	}
	return true
}

// subset reports whether everything want says, have says too. Cloudflare adds fields of its own to what it stores.
func subset(want, have any) bool {
	switch w := want.(type) {
	case map[string]any:
		h, ok := have.(map[string]any)
		if !ok {
			return false
		}
		for key, v := range w {
			if !subset(v, h[key]) {
				return false
			}
		}
		return true
	case []any:
		h, ok := have.([]any)
		return ok && slices.EqualFunc(w, h, func(a, b any) bool { return subset(a, b) })
	}
	return want == have
}

// Clean is the rules as they can be written back: without the fields Cloudflare sets itself.
func Clean(rules []Rule) []Rule {
	out := make([]Rule, len(rules))
	for i, r := range rules {
		c := Rule{}
		for key, v := range r {
			if key != "last_updated" && key != "version" {
				c[key] = v
			}
		}
		out[i] = c
	}
	return out
}
