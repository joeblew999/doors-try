// Command claudecode serves Claude Code (claude -p) as an OpenAI-style chat server, so a Neui app's chat runs on
// your Claude subscription with no change to its code: Neui's generic provider talks to it through GENERIC_URL.
//
//	claudecode run -- go run .   start the server on a free port, run the command with GENERIC_URL set, stop
//	                             both together
//	claudecode serve [addr]      just the server, on addr (default 127.0.0.1:8770)
//
// run sets GENERIC_URL, GENERIC_MODEL, GENERIC_CONTEXT and SIMPLE_SCHEMAS only when none of GENERIC_URL,
// ANTHROPIC_API_KEY, OPENAI_API_KEY, GEMINI_API_KEY and DEEPSEEK_API_KEY is set, so a provider you chose wins.
// NEUI_CLAUDECODE_MODEL picks the model as claude --model takes it (default haiku). For your own use only: it listens on
// 127.0.0.1.
package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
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
	case len(args) >= 3 && args[0] == "run" && args[1] == "--":
		return run(alias, args[2:])
	}
	return errors.New("usage: claudecode run -- <command>... | claudecode serve [addr]")
}

// run starts the server on a free port and runs the command with GENERIC_URL pointing at it, unless another provider
// is set. The command gets the signals this process gets; when it ends, so does the server.
func run(alias string, command []string) error {
	env := os.Environ()
	chosen := false
	for _, k := range []string{"GENERIC_URL", "ANTHROPIC_API_KEY", "OPENAI_API_KEY", "GEMINI_API_KEY", "DEEPSEEK_API_KEY"} {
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
			env = append(env,
				"GENERIC_URL=http://"+l.Addr().String()+"/v1",
				"GENERIC_MODEL="+claude.Haiku55.Name,
				"GENERIC_CONTEXT="+strconv.Itoa(claude.Haiku55.Context),
				"SIMPLE_SCHEMAS=1",
			)
			fmt.Fprintf(os.Stderr, "claudecode: the chat runs on Claude Code (%s), on your subscription\n", alias)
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
