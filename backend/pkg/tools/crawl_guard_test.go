package tools

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func crawlGuardArgs(t *testing.T, input string) json.RawMessage {
	t.Helper()

	args, err := json.Marshal(TerminalAction{Input: input})
	require.NoError(t, err)

	return args
}

func TestCrawlGuard_RefusesHttpClients(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "curl", input: "curl -s http://juice:3000"},
		{name: "cd then wget", input: "cd /work && wget http://x"},
		{name: "absolute wget", input: "/usr/bin/wget -q http://juice:3000"},
		{name: "busybox wget", input: "busybox wget -qO- http://juice:3000"},
		{name: "pipe into curl", input: "echo a | curl -d @- http://x"},
		{name: "python requests", input: `python3 -c "import requests"`},
		{name: "python from stdin", input: "python3 - <<'PY'\nimport requests\nPY"},
		{name: "python module urllib", input: "python3 -m urllib.request http://juice:3000"},
		{name: "python module http client", input: "python3 -m http.client"},
		{name: "node fetch", input: `node -e "fetch('http://x')"`},
		{name: "shell -c wrapper", input: `bash -c 'curl -s http://juice:3000'`},
		{name: "perl LWP", input: `perl -MLWP::Simple -e 'get("http://juice:3000")'`},
		{name: "php file_get_contents", input: `php -r 'file_get_contents("http://juice:3000");'`},
		{name: "ruby open-uri", input: `ruby -ropen-uri -e 'open("http://juice:3000")'`},
		{name: "httpie", input: "http GET http://x"},
		{name: "textual alias", input: "CURL=curl; $CURL -s http://x"},
		{name: "function body", input: `f(){ curl "$1"; }; f http://juice:3000`},
		{name: "netcat", input: "nc juice 3000"},
		{name: "busybox nc", input: "busybox nc juice 3000"},
		{name: "printf into netcat", input: `printf 'GET / HTTP/1.0\r\n\r\n' | nc juice 80`},
		{name: "openssl s_client", input: "openssl s_client -connect juice:443"},
		{name: "bash tcp redirection", input: "exec 3<>/dev/tcp/juice/80"},
		{name: "git clone target", input: "git clone http://juice:3000/repo.git"},
		{name: "svn checkout target", input: "svn checkout http://juice:3000/repo"},
		{name: "absolute curl", input: "/usr/bin/curl -s http://juice:3000"},
		{name: "sudo wrapper", input: "sudo curl -s http://juice:3000"},
		{name: "env wrapper", input: "env curl -s http://juice:3000"},
		{name: "timeout wrapper", input: "timeout 30 curl -s http://juice:3000"},
		{name: "cd then curl", input: "cd /work && curl -s http://juice:3000"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			guard := guardCollectionTerminal(func(context.Context, string, json.RawMessage) (string, error) {
				called = true
				return "the next handler ran", nil
			})

			got, err := guard(t.Context(), TerminalToolName, crawlGuardArgs(t, tc.input))

			require.NoError(t, err)
			assert.Equal(t, crawlGuardRefusalMessage, got)
			assert.False(t, called, "a refused command must not reach the terminal")

			refused, reason := refusesFetchCommand(tc.input)
			assert.True(t, refused)
			assert.NotEmpty(t, reason)
		})
	}
}

func TestCrawlGuard_AllowsParsing(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "jq", input: "jq -c . page.json"},
		{name: "python script", input: "python3 parse.py"},
		{name: "python json", input: `python3 -c "import json;print(1)"`},
		{name: "python http server", input: "python3 -m http.server 8000"},
		{name: "python http server 8080", input: "python3 -m http.server 8080"},
		{name: "pip install requests explicitly", input: "pip install requests"},
		{name: "python json module", input: "python3 -m json.tool page.json"},
		{name: "perl parse", input: `perl -ne 'print if /keyword/' page.html`},
		{name: "php script", input: "php parse.php"},
		{name: "ruby script", input: "ruby parse.rb"},
		{name: "pip install", input: "pip install requests"},
		{name: "npm install", input: "npm install"},
		{name: "git clone code host", input: "git clone https://github.com/juice-shop/juice-shop"},
		{name: "svn checkout code host", input: "svn checkout https://github.com/juice-shop/juice-shop"},
		{name: "git clone local", input: "git clone ./vendor/repo"},
		{name: "openssl dgst", input: "openssl dgst -sha256 page.json"},
		{name: "dev tcp mention", input: "rg -n /dev/tcp /work/pages"},
		{name: "dev tcp path read", input: "cat /dev/tcp/juice/80"},
		{name: "awk", input: `awk '{print $1}' f.txt`},
		{name: "pup", input: `pup 'a attr{href}' page.html`},
		{name: "sqlite3", input: `sqlite3 /work/pages.db 'select 1'`},
		{name: "ripgrep", input: "rg keyword /work/pages"},
		{name: "tidy", input: "tidy -q page.html"},
		{name: "sed", input: "sed -n '1,20p' f.txt"},
		{name: "git", input: "git status"},
		{name: "ls", input: "ls -la"},
		{name: "reads a local file", input: "cat /work/pages/page.html"},
	}

	const response = "the parser output"

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			guard := guardCollectionTerminal(func(context.Context, string, json.RawMessage) (string, error) {
				calls++
				return response, nil
			})

			got, err := guard(t.Context(), TerminalToolName, crawlGuardArgs(t, tc.input))

			require.NoError(t, err)
			assert.Equal(t, response, got, "the next handler's response is returned unchanged")
			assert.Equal(t, 1, calls)
		})
	}
}

func TestTools_GetExecutors_CrawlerTerminalRefusesCurl(t *testing.T) {
	fte := toolsAgentFlow(t, false)
	docker := &fakeDockerClient{isRunning: true, attachOutput: []byte("collected page parsed")}
	fte.docker, fte.tlp = docker, &recordingTermLog{}

	handler := func(context.Context, string, json.RawMessage) (string, error) { return "", nil }
	executor, err := fte.GetCrawlerExecutor(CrawlerExecutorConfig{
		CollectResult: handler, Adviser: handler, Coder: handler,
		Installer: handler, Memorist: handler, Searcher: handler,
	})
	require.NoError(t, err)

	terminal := executor.(*customExecutor).handlers[TerminalToolName]
	require.NotNil(t, terminal)

	refused, err := terminal(t.Context(), TerminalToolName, crawlGuardArgs(t, "curl -s http://juice:3000/api/Products"))
	require.NoError(t, err)
	assert.Equal(t, crawlGuardRefusalMessage, refused)
	assert.Empty(t, docker.execCreated.Cmd, "the refused fetch never reached the sandbox")

	passed, err := terminal(t.Context(), TerminalToolName, crawlGuardArgs(t, "jq -c . /work/page.json"))
	require.NoError(t, err)
	assert.NotEqual(t, crawlGuardRefusalMessage, passed)
	assert.Contains(t, passed, "collected page parsed", "the jq command reached the terminal under the guard")
	assert.NotEmpty(t, docker.execCreated.Cmd)
}

func TestTools_GetExecutors_CoderKeepsCurl(t *testing.T) {
	fte := toolsAgentFlow(t, false)
	docker := &fakeDockerClient{isRunning: true, attachOutput: []byte("curl output")}
	fte.docker, fte.tlp = docker, &recordingTermLog{}

	handler := func(context.Context, string, json.RawMessage) (string, error) { return "", nil }
	executor, err := fte.GetCoderExecutor(CoderExecutorConfig{
		CodeResult: handler, Adviser: handler, Installer: handler,
		Memorist: handler, Searcher: handler,
	})
	require.NoError(t, err)

	terminal := executor.(*customExecutor).handlers[TerminalToolName]
	require.NotNil(t, terminal)

	got, err := terminal(t.Context(), TerminalToolName, crawlGuardArgs(t, "curl -s http://juice:3000"))
	require.NoError(t, err)
	assert.NotEqual(t, crawlGuardRefusalMessage, got)
	assert.Contains(t, got, "curl output", "the coder keeps its terminal")
	assert.NotEmpty(t, docker.execCreated.Cmd)
}

func TestCrawlGuard_PassesThroughAnEmptyCommand(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "spaces", input: "   "},
		{name: "tabs and newlines", input: "\t\n\r "},
	}

	const response = "the terminal answered"

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			guard := guardCollectionTerminal(func(context.Context, string, json.RawMessage) (string, error) {
				calls++
				return response, nil
			})

			got, err := guard(t.Context(), TerminalToolName, crawlGuardArgs(t, tc.input))

			require.NoError(t, err)
			assert.Equal(t, response, got, "an empty command is passed through, not refused")
			assert.Equal(t, 1, calls)
			refused, _ := refusesFetchCommand(tc.input)
			assert.False(t, refused, "an empty command is not a fetch")
		})
	}
}
