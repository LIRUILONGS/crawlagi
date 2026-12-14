package tools

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
)

const crawlGuardRefusalMessage = "the terminal is not a fetch channel: use the crawl tool (a single URL is a crawl call with one seed and max_pages 1); curl/wget/http clients are refused for collection"

// guardCollectionTerminal refuses the crawler's HTTP clients while leaving its
// terminal for parsing, querying and reading what the crawl tool already fetched.
func guardCollectionTerminal(next ExecutorHandler) ExecutorHandler {
	return func(ctx context.Context, name string, args json.RawMessage) (string, error) {
		if name != TerminalToolName {
			return next(ctx, name, args)
		}

		var action TerminalAction
		if err := json.Unmarshal(args, &action); err != nil {
			// The terminal reports a malformed action exactly as it did before the guard existed.
			return next(ctx, name, args)
		}

		if refused, _ := refusesFetchCommand(action.Input); refused {
			return crawlGuardRefusalMessage, nil
		}

		return next(ctx, name, args)
	}
}

var fetchBinaries = map[string]struct{}{
	"curl": {}, "wget": {}, "httpie": {}, "http": {}, "xh": {}, "aria2c": {},
	"lynx": {}, "w3m": {}, "links": {}, "nc": {}, "ncat": {}, "socat": {},
}

var pythonHTTPModules = []string{"requests", "urllib", "urllib3", "httpx", "aiohttp", "http.client", "socket"}

var perlHTTPModules = []string{"LWP::", "HTTP::Tiny", "HTTP::Request", "IO::Socket", "Net::HTTP", "Net::FTP"}

var phpNetworkFunctions = []string{"curl_exec", "curl_init", "curl_multi", "fsockopen", "stream_socket_client", "socket_connect", "get_headers"}

var phpURLReaders = []string{"file_get_contents", "readfile", "fopen", "copy"}

var rubyHTTPModules = []string{"open-uri", "net/http", "net/https", "socket", "httparty", "rest-client", "faraday"}

var rubyHTTPMarkers = []string{"Net::HTTP", "URI.open", "open-uri", "HTTParty", "RestClient", "Faraday"}

// Cloning from a code host installs tooling; cloning from any other host fetches that target.
var codeHosts = []string{"github.com", "gitlab.com", "bitbucket.org", "codeberg.org", "gitee.com", "sourceforge.net"}

// refusesFetchCommand classifies a terminal command by the simple command it runs
// and the program it hands to an interpreter.
// Textual aliases assigned in the same command are followed. Out of reach: aliases produced by
// eval or command substitution, a function that only forwards its arguments (f(){ "$@"; }; f curl URL),
// an interpreter script read from a file instead of -c/-e/-r, and encoded or split payloads.
func refusesFetchCommand(cmd string) (bool, string) {
	aliases := make(map[string]string)

	for _, words := range shellCommands(expandHeredocs(cmd)) {
		if redirectsToDevTCP(words) {
			return true, "bash /dev/tcp redirect"
		}

		command := words

		for len(command) > 0 {
			if name, value, ok := splitAssignment(command[0]); ok {
				if binary := firstWord(value); binary != "" {
					if base := commandBase(binary); isFetchBinary(base) {
						aliases[name] = base
					}
				}
				command = command[1:]
				continue
			}

			switch base := commandBase(command[0]); base {
			case "sudo", "env", "command", "exec", "nohup", "time", "busybox":
				command = command[1:]
				continue
			case "timeout":
				if len(command) < 3 {
					command = nil
				} else {
					command = command[2:]
				}
				continue
			}

			break
		}

		if len(command) == 0 {
			continue
		}

		name := commandName(command[0], aliases)
		base := commandBase(name)
		args := command[1:]

		switch {
		case isNetcat(base):
			if fetchesThroughNetcat(base, args) {
				return true, base
			}
		case isFetchBinary(base):
			return true, base
		case isPythonCommand(base):
			if module := flagValue(args, "-m"); module != "" && isPythonFetchModule(module) {
				return true, base + " -m HTTP module"
			}
			if program := interpreterProgram(args, "-c", "-"); containsAnyWord(program, pythonHTTPModules) {
				return true, base + " HTTP client"
			}
		case isVersionedCommand(base, "perl"):
			if perlFetches(args) {
				return true, base + " HTTP client"
			}
		case isVersionedCommand(base, "php"):
			if phpFetches(interpreterProgram(args, "-r")) {
				return true, base + " HTTP client"
			}
		case isVersionedCommand(base, "ruby"):
			if rubyFetches(args) {
				return true, base + " HTTP client"
			}
		case base == "node" || base == "nodejs":
			if program := interpreterProgram(args, "-e", "--eval"); containsNodeFetch(program) {
				return true, base + " fetch"
			}
		case base == "openssl":
			if opensslSubcommand(args) == "s_client" {
				return true, "openssl s_client"
			}
		case base == "git" || base == "svn":
			if scmFetches(base, args) {
				return true, base + " fetch"
			}
		case isShellCommand(base):
			if program := interpreterProgram(args, "-c"); program != "" {
				if refused, _ := refusesFetchCommand(program); refused {
					return true, base + " -c"
				}
			}
		}
	}

	return false, ""
}

func isVersionedCommand(base, name string) bool {
	if !strings.HasPrefix(base, name) {
		return false
	}

	for _, r := range strings.TrimPrefix(base, name) {
		if r != '.' && (r < '0' || r > '9') {
			return false
		}
	}

	return true
}

func flagValue(args []string, flag string) string {
	for at, arg := range args {
		if arg == flag && at+1 < len(args) {
			return args[at+1]
		}
	}

	return ""
}

func isPythonFetchModule(module string) bool {
	for _, name := range pythonHTTPModules {
		if module == name || strings.HasPrefix(module, name+".") {
			return true
		}
	}

	return false
}

func perlFetches(args []string) bool {
	for _, arg := range args {
		if len(arg) > 2 && (strings.HasPrefix(arg, "-M") || strings.HasPrefix(arg, "-m")) &&
			containsAny(arg[2:], perlHTTPModules) {
			return true
		}
	}

	return containsAny(interpreterProgram(args, "-e", "-E", "-"), perlHTTPModules)
}

func phpFetches(program string) bool {
	if containsAny(program, phpNetworkFunctions) {
		return true
	}

	return strings.Contains(program, "://") && containsAny(program, phpURLReaders)
}

func rubyFetches(args []string) bool {
	for _, arg := range args {
		if len(arg) > 2 && strings.HasPrefix(arg, "-r") && slices.Contains(rubyHTTPModules, arg[2:]) {
			return true
		}
	}

	return containsAny(interpreterProgram(args, "-e", "-"), rubyHTTPMarkers)
}

func containsAny(text string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}

	return false
}

func opensslSubcommand(args []string) string {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
	}

	return ""
}

func scmFetches(base string, args []string) bool {
	verbs := []string{"clone"}
	if base == "svn" {
		verbs = []string{"checkout", "co", "export"}
	}

	for at, arg := range args {
		if !slices.Contains(verbs, arg) {
			continue
		}

		for _, remote := range args[at+1:] {
			if strings.HasPrefix(remote, "-") {
				continue
			}
			if host, ok := remoteHost(remote); ok && !isCodeHost(host) {
				return true
			}
		}
	}

	return false
}

// remoteHost returns the host of a repository URL or scp-style remote; a local path has none.
func remoteHost(arg string) (string, bool) {
	if strings.Contains(arg, "://") {
		parsed, err := url.Parse(arg)
		if err != nil || parsed.Hostname() == "" {
			return "", false
		}
		return strings.ToLower(parsed.Hostname()), true
	}

	if arg == "" || strings.HasPrefix(arg, "/") || strings.HasPrefix(arg, ".") || strings.HasPrefix(arg, "~") {
		return "", false
	}

	rest := arg
	if at := strings.LastIndexByte(rest, '@'); at >= 0 {
		rest = rest[at+1:]
	}

	colon := strings.IndexByte(rest, ':')
	if colon <= 0 || strings.Contains(rest[:colon], "/") {
		return "", false
	}

	return strings.ToLower(rest[:colon]), true
}

func isCodeHost(host string) bool {
	for _, codeHost := range codeHosts {
		if host == codeHost || strings.HasSuffix(host, "."+codeHost) {
			return true
		}
	}

	return false
}

func isShellCommand(base string) bool {
	switch base {
	case "sh", "bash", "dash", "zsh", "ash", "ksh":
		return true
	}

	return false
}

func redirectsToDevTCP(words []string) bool {
	for at, word := range words {
		marker := strings.Index(word, "/dev/tcp/")
		if marker < 0 {
			continue
		}
		if strings.ContainsAny(word[:marker], "<>") ||
			at > 0 && strings.ContainsAny(words[at-1], "<>") {
			return true
		}
	}

	return false
}

func isFetchBinary(base string) bool {
	_, ok := fetchBinaries[base]
	return ok
}

func isNetcat(base string) bool {
	return base == "nc" || base == "ncat" || base == "socat"
}

func fetchesThroughNetcat(base string, args []string) bool {
	for _, arg := range args {
		if arg == "-l" || arg == "--listen" {
			return false
		}
	}

	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			continue
		}

		if base == "socat" {
			lower := strings.ToLower(arg)
			if strings.Contains(lower, "tcp:") || strings.Contains(lower, "udp:") ||
				strings.Contains(lower, "openssl:") || strings.Contains(lower, "http:") ||
				strings.Contains(lower, "https:") || strings.Contains(lower, "://") {
				return true
			}
			continue
		}

		// netcat reads or writes a socket as soon as it is given a host or a port.
		return true
	}

	return false
}

func isPythonCommand(base string) bool {
	return isVersionedCommand(base, "python")
}

// interpreterProgram returns the text an interpreter runs from a flag or stdin.
func interpreterProgram(args []string, flags ...string) string {
	for at, arg := range args {
		for _, flag := range flags {
			if arg == flag {
				return strings.Join(args[at+1:], " ")
			}
		}
	}

	return ""
}

func containsNodeFetch(program string) bool {
	compact := strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "").Replace(program)
	return strings.Contains(compact, "fetch(") ||
		strings.Contains(compact, "http.request") ||
		strings.Contains(compact, "https.request")
}

func containsAnyWord(text string, words []string) bool {
	for _, word := range words {
		for at := 0; at < len(text); {
			found := strings.Index(text[at:], word)
			if found < 0 {
				break
			}
			found += at
			end := found + len(word)
			if (found == 0 || !isIdentifierByte(text[found-1])) &&
				(end == len(text) || !isIdentifierByte(text[end])) {
				return true
			}
			at = found + 1
		}
	}

	return false
}

func isIdentifierByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func commandName(word string, aliases map[string]string) string {
	if !strings.HasPrefix(word, "$") {
		return word
	}

	key := strings.TrimPrefix(word, "$")
	if strings.HasPrefix(key, "{") {
		end := strings.IndexByte(key, '}')
		if end < 0 {
			return word
		}
		key = key[1:end]
	}

	if name, ok := aliases[key]; ok {
		return name
	}

	return word
}

func commandBase(word string) string {
	if at := strings.LastIndexByte(word, '/'); at >= 0 {
		return word[at+1:]
	}
	return word
}

func splitAssignment(word string) (name, value string, ok bool) {
	at := strings.IndexByte(word, '=')
	if at <= 0 {
		return "", "", false
	}

	name = word[:at]
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && c >= '0' && c <= '9' {
			continue
		}
		return "", "", false
	}

	return name, word[at+1:], true
}

func firstWord(value string) string {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

// expandHeredocs folds a heredoc body into the line that opened it, so an
// interpreter reading its program from stdin is classified like one given -c.
func expandHeredocs(cmd string) string {
	lines := strings.Split(cmd, "\n")
	out := make([]string, 0, len(lines))

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if at := findUnquoted(line, "<<"); at >= 0 {
			if delimiter := heredocDelimiter(line, at); delimiter != "" {
				j := i + 1
				for ; j < len(lines); j++ {
					if strings.TrimSpace(lines[j]) == delimiter {
						break
					}
				}
				if j < len(lines) {
					line += " " + strings.Join(lines[i+1:j], " ")
					i = j
				}
			}
		}
		out = append(out, line)
	}

	return strings.Join(out, "\n")
}

func heredocDelimiter(line string, at int) string {
	rest := strings.TrimPrefix(line[at+2:], "-")
	rest = strings.TrimLeft(rest, " \t")

	end := strings.IndexAny(rest, " \t;|&<>")
	if end < 0 {
		end = len(rest)
	}

	return strings.Trim(rest[:end], `"'`)
}

func findUnquoted(text, marker string) int {
	quote := byte(0)

	for i := 0; i+len(marker) <= len(text); i++ {
		c := text[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else if c == '\\' && quote == '"' {
				i++
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '\\':
			i++
		case strings.HasPrefix(text[i:], marker):
			return i
		}
	}

	return -1
}

// shellCommands splits a command line into simple commands, honouring quotes and
// treating pipes, lists and grouping as boundaries.
func shellCommands(cmd string) [][]string {
	var commands [][]string
	var words []string
	var word strings.Builder

	quote := byte(0)

	flushWord := func() {
		if word.Len() > 0 {
			words = append(words, word.String())
			word.Reset()
		}
	}
	flushCommand := func() {
		flushWord()
		if len(words) > 0 {
			commands = append(commands, words)
			words = nil
		}
	}

	for i := 0; i < len(cmd); i++ {
		c := cmd[i]

		if quote != 0 {
			switch {
			case c == quote:
				quote = 0
			case c == '\\' && quote == '"' && i+1 < len(cmd):
				i++
				word.WriteByte(cmd[i])
			default:
				word.WriteByte(c)
			}
			continue
		}

		switch c {
		case '\'', '"':
			quote = c
		case '\\':
			if i+1 < len(cmd) {
				i++
				word.WriteByte(cmd[i])
			}
		case ' ', '\t', '\r':
			flushWord()
		case '\n', ';', '(', ')', '{', '}':
			flushCommand()
		case '&', '|':
			flushCommand()
			if i+1 < len(cmd) && cmd[i+1] == c {
				i++
			}
		default:
			word.WriteByte(c)
		}
	}

	flushCommand()
	return commands
}
