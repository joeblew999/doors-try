// Package cf runs Cloudflare's own command line, cf, on this repo's cf login: a named profile made once on a machine
// by cf's device login, with only the scopes this repo needs. Nothing is kept in a keychain or a file of ours, and no
// API token is made: cf holds its own login. The same way github.com/joeblew999/mise-cloudflare does it.
package cf

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// Scopes is what setting up an app on Cloudflare needs, and no more: the account and its domains to read, tunnels and
// DNS records to write, and the three kinds of rule (cache, configuration, rate limiting).
var Scopes = []string{
	"account:read", "user:read", "zone:read",
	"argotunnel.read", "argotunnel.write",
	"dns.read", "dns.write",
	"cache-settings.read", "cache-settings.write",
	"config-settings.read", "config-settings.write",
	"zone-waf.read", "zone-waf.write",
}

// CF is cf on one profile, on one account (once known).
type CF struct {
	Profile string
	Account string
}

func (c CF) cmd(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "cf", append(args, "--profile", c.Profile)...)
	cmd.Env = os.Environ()
	if c.Account != "" {
		cmd.Env = append(cmd.Env, "CLOUDFLARE_ACCOUNT_ID="+c.Account)
	}
	return cmd
}

// Error is a cf command that failed, with what it printed.
type Error struct {
	Args   []string
	Output string
}

func (e *Error) Error() string {
	out := e.Output
	// A call cf can't take prints its whole help first, then the error in a box: only the box says what went wrong.
	for _, box := range []string{"┌ APIError", "┌ Error"} {
		if i := strings.Index(out, box); i >= 0 {
			out = out[i:]
			if j := strings.Index(out, "└"); j >= 0 {
				out = out[:j+len("└")]
			}
			break
		}
	}
	return fmt.Sprintf("cf %s:\n%s", strings.Join(e.Args, " "), out)
}

// NotFound reports whether err is cf saying the thing asked for isn't there.
func NotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && (strings.Contains(e.Output, "404") || strings.Contains(e.Output, "could not find"))
}

// JSON runs cf with args and decodes what it prints into out. cf prints an API answer's result, or the whole answer
// with the result inside. out may be nil.
func (c CF) JSON(ctx context.Context, out any, args ...string) error {
	cmd := c.cmd(ctx, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return &Error{Args: args, Output: strings.TrimSpace(stdout.String() + "\n" + stderr.String())}
	}
	if out == nil {
		return nil
	}
	b := bytes.TrimSpace(stdout.Bytes())
	var env struct {
		Result json.RawMessage `json:"result"`
	}
	if json.Unmarshal(b, &env) == nil && len(env.Result) > 0 {
		b = env.Result
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("cf %s printed %.300s: %w", strings.Join(args, " "), b, err)
	}
	return nil
}

// Who is cf auth whoami.
type Who struct {
	Authenticated bool     `json:"authenticated"`
	Scopes        []string `json:"scopes"`
}

// Whoami is the profile's login; not logged in is Authenticated false, not an error.
func (c CF) Whoami(ctx context.Context) (Who, error) {
	var who Who
	out, _ := c.cmd(ctx, "auth", "whoami").Output() // not logged in, it still prints JSON
	if err := json.Unmarshal(out, &who); err != nil {
		return who, fmt.Errorf("cf auth whoami printed %.300s: %w", out, err)
	}
	return who, nil
}

// Missing is the scopes of Scopes the login doesn't hold.
func (w Who) Missing() []string {
	var missing []string
	for _, s := range Scopes {
		if !slices.Contains(w.Scopes, s) {
			missing = append(missing, s)
		}
	}
	return missing
}

// Login makes or remakes the profile's login with Scopes: cf's device login, a link and a code to approve on any
// device. It prints them and waits until that is done.
func (c CF) Login(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "cf", append([]string{"auth", "create", c.Profile, "--device", "--scopes"}, Scopes...)...)
	cmd.Env = os.Environ()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cf auth create %s: %w", c.Profile, err)
	}
	return nil
}
