// Command claudecode serves Claude Code (claude -p) as an OpenAI-style chat server, so an app's AI runs on your Claude
// subscription with no change to its code: the app is started with its own settings pointing at the server.
//
//	claudecode run [-env file]... -- go run .   start the server on a free port, run the command with the settings
//	                                            in the files, stop both together
//	claudecode serve [addr]                     just the server, on addr (default 127.0.0.1:8770)
//
// A settings file says which of an app's settings get the server's address: NAME=value lines, where {chat} stands
// for the address, and # starts a comment. A file that isn't there is skipped. A setting you have set yourself is
// left as it is. Nothing is served or set when you have chosen a provider yourself: one of ANTHROPIC_API_KEY,
// OPENAI_API_KEY, GEMINI_API_KEY or DEEPSEEK_API_KEY is set.
//
// NEUI_CLAUDECODE_MODEL picks the model as claude --model takes it (default haiku). For your own use only: the server
// listens on 127.0.0.1.
package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"github.com/joeblew999/doors-try/internal/claudecode"
	"neui.dev/provider/claude"
)

func main() {
	if err := cli(os.Args[1:]); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			os.Exit(exit.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "claudecode:", err)
		os.Exit(1)
	}
}

const usage = "usage: claudecode run [-env file]... -- <command>... | claudecode serve [addr]"

func cli(args []string) error {
	alias := os.Getenv("NEUI_CLAUDECODE_MODEL")
	if alias == "" {
		alias = "haiku"
	}
	switch {
	case len(args) >= 1 && args[0] == "serve":
		addr := "127.0.0.1:8770"
		if len(args) > 1 {
			addr = args[1]
		}
		l, err := net.Listen("tcp", addr)
		if err != nil {
			return err
		}
		p, err := claudecode.New(alias, claude.Haiku55)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "claudecode: Claude Code (%s) as an OpenAI-style server on http://%s/v1\n", alias, l.Addr())
		return http.Serve(l, p.OpenAI())
	case len(args) >= 1 && args[0] == "run":
		var files []string
		rest := args[1:]
		for len(rest) >= 2 && rest[0] == "-env" {
			files, rest = append(files, rest[1]), rest[2:]
		}
		if len(rest) < 2 || rest[0] != "--" {
			return errors.New(usage)
		}
		return run(alias, files, rest[1:])
	}
	return errors.New(usage)
}

// providerKeys are the keys that mean you chose a provider yourself.
var providerKeys = []string{"ANTHROPIC_API_KEY", "OPENAI_API_KEY", "GEMINI_API_KEY", "DEEPSEEK_API_KEY"}

// run starts the server on a free port and runs the command with the files' settings pointing at it, unless you
// chose a provider. The command gets the signals this process gets; when it ends, so does the server.
func run(alias string, files, command []string) error {
	env := os.Environ()
	chosen := false
	for _, k := range providerKeys {
		if os.Getenv(k) != "" {
			chosen = true
		}
	}
	if !chosen {
		p, err := claudecode.New(alias, claude.Haiku55)
		if err != nil {
			fmt.Fprintln(os.Stderr, "claudecode: no chat:", err)
		} else {
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				return err
			}
			p.Log = func(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...) }
			go func() { _ = http.Serve(l, p.OpenAI()) }()
			var set []string
			for _, file := range files {
				text, err := os.ReadFile(file)
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				if err != nil {
					return err
				}
				more, err := settings(string(text), "http://"+l.Addr().String()+"/v1", os.LookupEnv)
				if err != nil {
					return fmt.Errorf("%s: %w", file, err)
				}
				env = append(env, more...)
				for _, kv := range more {
					set = append(set, strings.SplitN(kv, "=", 2)[0])
				}
			}
			fmt.Fprintf(os.Stderr, "claudecode: AI on Claude Code (%s), on your subscription; set %s\n", alias, strings.Join(set, ", "))
		}
	}
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Env = env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		for s := range signals {
			_ = cmd.Process.Signal(s)
		}
	}()
	return cmd.Wait()
}

// settings is a settings file's NAME=value lines as environment entries, with {chat} replaced by the server's
// address. A setting that is already set (isSet) is left out, so what you set yourself wins.
func settings(text, chat string, isSet func(string) (string, bool)) ([]string, error) {
	var env []string
	for n, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		name = strings.TrimSpace(name)
		if !ok || name == "" || strings.ContainsAny(name, " \t") {
			return nil, fmt.Errorf("line %d: want NAME=value, got %q", n+1, line)
		}
		if _, set := isSet(name); set {
			continue
		}
		env = append(env, name+"="+strings.ReplaceAll(strings.TrimSpace(value), "{chat}", chat))
	}
	return env, nil
}
