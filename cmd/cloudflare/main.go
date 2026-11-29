// Command cloudflare sets Cloudflare up for the deployed apps, with cf, Cloudflare's own command line, on this repo's
// cf login (docs/deploy.md). One tunnel serves every app; each app has a route in it and a proxied DNS record, and
// three rules cover the apps' hostnames. Cloudflare is the only record: nothing is kept on this machine, and running a
// command again changes nothing that is already right.
//
//	cloudflare login                      this repo's cf login, once on a machine: a link and a code to approve
//	cloudflare status                     what Cloudflare has: each hostname and its app, the DNS records, the rules
//	cloudflare add <app> <hostname>       route the hostname to the app (its name on Fly), and bring the rest in line
//	cloudflare remove <hostname>          take the hostname out, and bring the rest in line
//	cloudflare token                      print the tunnel's token, for the connector
//
// add and remove take -n first to show what they would change and change nothing. status exits 1 when something is
// not in line. DOORS_TRY_CF_PROFILE names the cf login (default doors-try).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joeblew999/doors-try/internal/cf"
	"github.com/joeblew999/doors-try/internal/edge"
)

const tunnelName = "doors-try"

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "cloudflare:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	profile := os.Getenv("DOORS_TRY_CF_PROFILE")
	if profile == "" {
		profile = "doors-try"
	}
	c := cf.CF{Profile: profile}
	dry := len(args) > 1 && args[1] == "-n"
	if dry {
		args = append(args[:1], args[2:]...)
	}
	if len(args) == 1 && args[0] == "login" {
		return c.Login(ctx)
	}
	who, err := c.Whoami(ctx)
	if err != nil {
		return err
	}
	if !who.Authenticated {
		return fmt.Errorf("the cf login %q is not signed in: mise run cloudflare:login", profile)
	}
	if missing := who.Missing(); len(missing) > 0 {
		return fmt.Errorf("the cf login %q lacks %s: mise run cloudflare:login", profile, strings.Join(missing, ", "))
	}
	e := &edgeOps{c: c, ctx: ctx, dry: dry, zones: map[string]zone{}}
	switch {
	case len(args) == 1 && args[0] == "status":
		e.dry = true
		return e.sync(func(r []edge.Route) []edge.Route { return r }, true)
	case len(args) == 3 && args[0] == "add":
		return e.sync(func(r []edge.Route) []edge.Route { return edge.With(r, args[1], args[2]) }, false)
	case len(args) == 2 && args[0] == "remove":
		return e.sync(func(r []edge.Route) []edge.Route { return edge.Without(r, args[1]) }, false)
	case len(args) == 1 && args[0] == "token":
		return e.token()
	}
	return errors.New("usage: cloudflare login | status | add [-n] <app> <hostname> | remove [-n] <hostname> | token")
}

type zone struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Account struct {
		ID string `json:"id"`
	} `json:"account"`
}

type edgeOps struct {
	c      cf.CF
	ctx    context.Context
	dry    bool
	zones  map[string]zone // by hostname
	differ bool            // something is, or was, not in line
}

// say prints one line: what is right already, or what is changed (or would be, with -n).
func (e *edgeOps) say(right bool, format string, args ...any) {
	mark := "ok   "
	if !right {
		e.differ = true
		mark = "set  "
		if e.dry {
			mark = "DIFF "
		}
	}
	fmt.Printf("%s %s\n", mark, fmt.Sprintf(format, args...))
}

// zoneOf is the domain on Cloudflare a hostname is in: the longest of its endings that is one.
func (e *edgeOps) zoneOf(hostname string) (zone, error) {
	if z, ok := e.zones[hostname]; ok {
		return z, nil
	}
	labels := strings.Split(hostname, ".")
	for i := 0; i < len(labels)-1; i++ {
		var zs []zone
		if err := e.c.JSON(e.ctx, &zs, "zones", "list", "--name", strings.Join(labels[i:], ".")); err != nil {
			return zone{}, err
		}
		if len(zs) > 0 {
			e.zones[hostname] = zs[0]
			return zs[0], nil
		}
	}
	return zone{}, fmt.Errorf("%s is in no domain this cf login can see", hostname)
}

type tunnel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// account is the Cloudflare account: the one the cf login has, when it has one.
func (e *edgeOps) account() error {
	if e.c.Account != "" {
		return nil
	}
	var accounts []struct {
		ID string `json:"id"`
	}
	if err := e.c.JSON(e.ctx, &accounts, "accounts", "list"); err != nil {
		return err
	}
	if len(accounts) != 1 {
		return fmt.Errorf("the cf login sees %d accounts: set CLOUDFLARE_ACCOUNT_ID to the one to use", len(accounts))
	}
	e.c.Account = accounts[0].ID
	return nil
}

// tunnel finds the tunnel by its name. make creates it when it isn't there.
func (e *edgeOps) tunnel(make bool) (*tunnel, error) {
	if id := os.Getenv("CLOUDFLARE_ACCOUNT_ID"); id != "" {
		e.c.Account = id
	}
	if err := e.account(); err != nil {
		return nil, err
	}
	var ts []tunnel
	if err := e.c.JSON(e.ctx, &ts, "tunnels", "list", "--name", tunnelName, "--is-deleted", "false"); err != nil {
		return nil, err
	}
	for _, t := range ts {
		if t.Name == tunnelName {
			return &t, nil
		}
	}
	if !make || e.dry {
		return nil, nil
	}
	var t tunnel
	body, _ := json.Marshal(map[string]any{"name": tunnelName, "config_src": "cloudflare"})
	if err := e.c.JSON(e.ctx, &t, "tunnels", "create", "--body", string(body)); err != nil {
		return nil, err
	}
	return &t, nil
}

// sync reads the tunnel's routes, changes them with change, and brings the DNS records and the rules in line with
// the result.
func (e *edgeOps) sync(change func([]edge.Route) []edge.Route, statusOnly bool) error {
	t, err := e.tunnel(!statusOnly)
	if err != nil {
		return err
	}
	var have []edge.Route
	if t == nil {
		e.say(false, "the tunnel %q: there is none", tunnelName)
	} else {
		e.say(true, "the tunnel %q", tunnelName)
		var conf struct {
			Config struct {
				Ingress []edge.Route `json:"ingress"`
			} `json:"config"`
		}
		if err := e.c.JSON(e.ctx, &conf, "tunnels", "config", "get", t.ID); err != nil && !cf.NotFound(err) {
			return err
		}
		have = conf.Config.Ingress
	}
	want := change(have)
	if len(have) == 0 && statusOnly {
		want = nil
	}

	// The routes.
	routesRight := sameRoutes(have, want)
	for _, r := range want {
		if r.Hostname != "" {
			e.say(routesRight || has(have, r), "the route %s -> %s", r.Hostname, r.Service)
		}
	}
	for _, r := range have {
		if r.Hostname != "" && !hasHost(want, r.Hostname) {
			e.say(false, "the route %s: taken out", r.Hostname)
		}
	}
	if !routesRight && !e.dry && t != nil {
		body, _ := json.Marshal(map[string]any{"config": map[string]any{"ingress": want}})
		if err := e.c.JSON(e.ctx, nil, "tunnels", "config", "update", t.ID, "--body", string(body)); err != nil {
			return err
		}
	}

	// A proxied DNS record for each hostname, pointing at the tunnel; none for a hostname that was taken out.
	hosts := edge.Hostnames(want)
	gone := []string{}
	for _, r := range have {
		if r.Hostname != "" && !hasHost(want, r.Hostname) {
			gone = append(gone, r.Hostname)
		}
	}
	if t != nil {
		for _, h := range hosts {
			if err := e.record(h, t.ID+".cfargotunnel.com"); err != nil {
				return err
			}
		}
		for _, h := range gone {
			if err := e.record(h, ""); err != nil {
				return err
			}
		}
	}

	// The three rules, in each domain the hostnames are in.
	byZone := map[string][]string{}
	zoneOrder := []zone{}
	for _, h := range append(append([]string{}, hosts...), gone...) {
		z, err := e.zoneOf(h)
		if err != nil {
			return err
		}
		if _, ok := byZone[z.ID]; !ok {
			byZone[z.ID] = []string{}
			zoneOrder = append(zoneOrder, z)
		}
		if hasHost(want, h) {
			byZone[z.ID] = append(byZone[z.ID], h)
		}
	}
	for _, z := range zoneOrder {
		for _, k := range edge.Kinds {
			if err := e.rule(z, k, byZone[z.ID]); err != nil {
				return err
			}
		}
	}
	if statusOnly && e.differ {
		return errors.New("Cloudflare is not in line with the tunnel's routes: mise run cloudflare:add <app> <hostname> brings it in line")
	}
	return nil
}

// record makes hostname a proxied CNAME to target, or removes the record when target is empty.
func (e *edgeOps) record(hostname, target string) error {
	z, err := e.zoneOf(hostname)
	if err != nil {
		return err
	}
	var recs []struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		Content string `json:"content"`
		Proxied bool   `json:"proxied"`
	}
	if err := e.c.JSON(e.ctx, &recs, "dns", "records", "list", "--zone", z.Name, "--name", hostname); err != nil {
		return err
	}
	if target == "" {
		for _, r := range recs {
			e.say(false, "the DNS record %s: removed", hostname)
			if !e.dry {
				if err := e.c.JSON(e.ctx, nil, "dns", "records", "delete", r.ID, "--zone", z.Name); err != nil {
					return err
				}
			}
		}
		return nil
	}
	body, _ := json.Marshal(map[string]any{"type": "CNAME", "name": hostname, "content": target, "proxied": true, "ttl": 1, "comment": "doors-try"})
	switch {
	case len(recs) == 0:
		e.say(false, "the DNS record %s -> the tunnel, proxied", hostname)
		if !e.dry {
			return e.c.JSON(e.ctx, nil, "dns", "records", "create", "--zone", z.Name, "--body", string(body))
		}
	case len(recs) == 1 && recs[0].Type == "CNAME" && recs[0].Content == target && recs[0].Proxied:
		e.say(true, "the DNS record %s -> the tunnel, proxied", hostname)
	case len(recs) == 1:
		e.say(false, "the DNS record %s -> the tunnel, proxied (it was %s %s)", hostname, recs[0].Type, recs[0].Content)
		if !e.dry {
			return e.c.JSON(e.ctx, nil, "dns", "records", "edit", recs[0].ID, "--zone", z.Name, "--body", string(body))
		}
	default:
		return fmt.Errorf("%s has %d DNS records: remove the ones that aren't the tunnel's", hostname, len(recs))
	}
	return nil
}

// rule brings one kind of rule in line for the hostnames of one domain, leaving the domain's other rules as they are.
func (e *edgeOps) rule(z zone, k edge.Kind, hostnames []string) error {
	var set struct {
		Rules []edge.Rule `json:"rules"`
	}
	if err := e.c.JSON(e.ctx, &set, "rulesets", "entrypoint", "get", k.Phase, "--zone", z.Name); err != nil && !cf.NotFound(err) {
		return err
	}
	rules, changed := k.Merge(set.Rules, k.Want(hostnames))
	e.say(!changed, "%s, on %s", k.What, strings.Join(hostnames, ", "))
	if !changed || e.dry {
		return nil
	}
	body, _ := json.Marshal(map[string]any{"rules": edge.Clean(rules)})
	return e.c.JSON(e.ctx, nil, "rulesets", "entrypoint", "update", k.Phase, "--zone", z.Name, "--body", string(body))
}

// token prints the tunnel's token, which is what cloudflared runs with.
func (e *edgeOps) token() error {
	t, err := e.tunnel(false)
	if err != nil {
		return err
	}
	if t == nil {
		return fmt.Errorf("there is no tunnel %q yet: mise run cloudflare:add <app> <hostname>", tunnelName)
	}
	var token string
	if err := e.c.JSON(e.ctx, &token, "tunnels", "token", "get", t.ID); err != nil {
		return err
	}
	fmt.Print(token)
	return nil
}

func has(routes []edge.Route, r edge.Route) bool {
	for _, x := range routes {
		if x == r {
			return true
		}
	}
	return false
}

func hasHost(routes []edge.Route, hostname string) bool {
	for _, x := range routes {
		if x.Hostname == hostname {
			return true
		}
	}
	return false
}

func sameRoutes(a, b []edge.Route) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
