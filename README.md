<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Geist+Pixel&amp;family=Google+Sans+Code:ital,wght,MONO@0,300..800,1;1,300..800,1&amp;family=Roboto:ital,wght@0,100..900;1,100..900&amp;display=swap" rel="stylesheet">

<style>
  .zenith-docs { font-family: "Roboto", Arial, sans-serif; line-height: 1.6; }
  .zenith-docs h1 { font-family: "Geist Pixel", "Courier New", monospace; }
  .zenith-docs pre, .zenith-docs code { font-family: "Google Sans Code", ui-monospace, Consolas, monospace; }
</style>

<div class="zenith-docs">
  <h1 align="center">Zenith</h1>
  <p align="center">Load configuration files into Go structs.</p>
  <p align="center">
    <a href="https://github.com/maneeshaindrachapa/zenith/actions/workflows/test-coverage.yml"><img src="https://github.com/maneeshaindrachapa/zenith/actions/workflows/test-coverage.yml/badge.svg" alt="test-coverage" /></a>
    <a href="https://github.com/maneeshaindrachapa/zenith/blob/main/LICENSE"><img src="https://img.shields.io/github/license/maneeshaindrachapa/zenith" alt="License" /></a>
    
  </p>

  <p>
    Zenith is a Go library for reading JSON, YAML, TOML, and dotenv files.
    It chooses a decoder, maps settings into exported struct fields, applies
    defaults, and reports configuration errors. It is not a standalone settings
    editor: applications decide which settings users can change.
  </p>
  <p>
    <a href="#quick-start">Quick start</a> &middot;
    <a href="#load-and-decode">Load and Decode</a> &middot;
    <a href="#file-formats">File formats</a> &middot;
    <a href="#field-mapping">Field mapping</a> &middot;
    <a href="#validation">Validation</a> &middot;
    <a href="#error-handling">Error handling</a> &middot;
    <a href="#codecs-and-registry">Codecs and registry</a> &middot;
    <a href="#compatibility">Compatibility</a> &middot;
    <a href="#contributing">Contributing</a>
  </p>

  <h2 id="quick-start">Quick start</h2>
  <p>
    Install from your application's Go module. The current repository requires
    <strong>Go 1.26.1 or newer</strong>. This README describes the current main
    branch; consult the README at your chosen release tag when pinning a version.
  </p>
  <pre><code class="language-sh">go get github.com/maneeshaindrachapa/zenith</code></pre>

  <h3>1. Create config.json</h3>
  <pre><code class="language-json">{
  "name": "Zenith",
  "port": 8080,
  "enabled": true,
  "timeout": "5s"
}</code></pre>

  <h3>2. Create main.go</h3>
  <pre><code class="language-go">package main

import (
	"fmt"
	"log"
	"time"

	"github.com/maneeshaindrachapa/zenith"
)

type Config struct {
	Name    string        `json:"name" required:"true"`
	Port    int           `json:"port" default:"8080"`
	Enabled bool          `json:"enabled"`
	Timeout time.Duration `json:"timeout" default:"5s"`
}

func main() {
	var cfg Config
	if err := zenith.Load("config.json", &amp;cfg, zenith.WithStrictMapping()); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s: port=%d enabled=%t timeout=%s\n",
		cfg.Name, cfg.Port, cfg.Enabled, cfg.Timeout)
}</code></pre>

  <h3>3. Run the application</h3>
  <p>Keep both files in the application's working directory, then run:</p>
  <pre><code class="language-sh">go run .</code></pre>
  <p>Expected output:</p>
  <pre><code class="language-text">Zenith: port=8080 enabled=true timeout=5s</code></pre>

  <h2 id="load-and-decode">Load and Decode</h2>
  <table>
    <thead><tr><th>Function</th><th>Use it when</th></tr></thead>
    <tbody>
      <tr><td><code>zenith.Load(path, &amp;cfg, opts...)</code></td><td>Settings are in a file. Its extension selects the decoder.</td></tr>
      <tr><td><code>zenith.Decode(data, format, &amp;cfg, opts...)</code></td><td>You already have the bytes and can name the format.</td></tr>
    </tbody>
  </table>
  <p>
    Both functions require a non-nil pointer to a struct. They do not accept a map
    as the target. The following snippets reuse <code>Config</code> from the quick
    start and run inside your application.
  </p>
  <pre><code class="language-go">var cfg Config
if err := zenith.Decode(
	[]byte(`{"name":"Zenith","enabled":true}`),
	"json",
	&amp;cfg,
	zenith.WithStrictMapping(),
); err != nil {
	log.Fatal(err)
}
fmt.Printf("%s: port=%d enabled=%t timeout=%s\n",
	cfg.Name, cfg.Port, cfg.Enabled, cfg.Timeout)</code></pre>
  <p>
    Missing <code>port</code> and <code>timeout</code> use their defaults.
    <code>Load</code> resolves relative paths from the process's working directory,
    not from the Go source file. A path without an extension returns
    <code>ErrMissingExtension</code>.
  </p>

  <h2 id="file-formats">File formats</h2>
  <table>
    <thead><tr><th>Format</th><th>File extensions</th><th>Names for Decode</th></tr></thead>
    <tbody>
      <tr><td>JSON</td><td><code>.json</code></td><td><code>json</code></td></tr>
      <tr><td>YAML</td><td><code>.yaml</code>, <code>.yml</code></td><td><code>yaml</code>, <code>yml</code></td></tr>
      <tr><td>TOML</td><td><code>.toml</code></td><td><code>toml</code></td></tr>
      <tr><td>dotenv</td><td><code>.env</code>, <code>.dotenv</code></td><td><code>env</code>, <code>dotenv</code></td></tr>
    </tbody>
  </table>
  <p>Format names are case-insensitive; surrounding spaces and a leading dot are accepted.</p>
  <details>
    <summary>The same settings in YAML, TOML, and dotenv</summary>
    <h3>config.yaml</h3>
    <pre><code class="language-yaml">name: Zenith
port: 8080
enabled: true
timeout: 5s</code></pre>
    <h3>config.toml</h3>
    <pre><code class="language-toml">name = "Zenith"
port = 8080
enabled = true
timeout = "5s"</code></pre>
    <h3>config.env</h3>
    <pre><code class="language-sh">NAME=Zenith
PORT=8080
ENABLED=true
TIMEOUT=5s</code></pre>
    <p>
      Dotenv values are strings that the mapper converts to the target field
      types. Zenith reads the file; it does not read or modify the process's
      environment variables. Single quotes and inline <code>#</code> text in
      unquoted values are literal. Double-quoted values must be complete
      Go-quoted strings, without trailing comments.
    </p>
  </details>

  <h2 id="field-mapping">Field mapping</h2>
  <ul>
    <li>Only exported, settable struct fields are mapped.</li>
    <li>Field names and aliases from <code>zenith</code>, <code>json</code>, <code>env</code>, and <code>mapstructure</code> tags are recognized.</li>
    <li>Matching ignores case, underscores, and hyphens: <code>max_connections</code>, <code>max-connections</code>, and <code>MaxConnections</code> match.</li>
    <li>A <code>-</code> name in a recognized tag excludes the field from input mapping.</li>
    <li>Avoid multiple input keys that normalize to the same name.</li>
  </ul>
  <p>
    Supported targets include strings, booleans, signed and unsigned integers,
    floats, durations, slices, nested structs, pointers, and fields implementing
    Go's <code>encoding.TextUnmarshaler</code>.
  </p>
  <pre><code class="language-go">type Database struct {
	Host string `json:"host" required:"true"`
	Port int    `json:"port" default:"5432"`
}

type ServiceConfig struct {
	Database Database `json:"database"`
	Hosts    []string `json:"hosts"`
	Ignored  string   `json:"-"`
}</code></pre>
  <p>
    Nested objects map to nested structs; arrays map to slices. String durations
    such as <code>250ms</code> and <code>5s</code> use Go duration syntax. Numeric
    durations are interpreted as nanoseconds.
  </p>

  <h3>Defaults and empty values</h3>
  <table>
    <thead><tr><th>Input</th><th>Behavior</th></tr></thead>
    <tbody>
      <tr><td>Missing key with a <code>default</code> tag</td><td>The default is converted and assigned.</td></tr>
      <tr><td>Missing optional key without a default</td><td>The existing field value is unchanged.</td></tr>
      <tr><td>Explicit <code>""</code></td><td>Does not trigger a default; normally overwrites a string field.</td></tr>
      <tr><td><code>null</code></td><td>Does not assign a new field value. Use application validation when null or zero values are unacceptable.</td></tr>
    </tbody>
  </table>
  <p>To preserve existing values when an input contains an empty string:</p>
  <pre><code class="language-go">cfg := Config{Name: "existing", Port: 9000}
if err := zenith.Decode(
	[]byte(`{"name":"existing","port":""}`),
	"json",
	&amp;cfg,
	zenith.WithPreserveExistingOnEmpty(),
); err != nil {
	log.Fatal(err)
}
fmt.Println(cfg.Port)</code></pre>
  <p>
    This prints <code>9000</code>. Missing required fields still fail, even when a
    target already has values; include required input keys when loading.
    Required empty strings are also rejected with the preserve option.
  </p>

  <h2 id="validation">Validation</h2>
  <p>
    Required fields can use <code>required:"true"</code>,
    <code>validate:"required"</code>, or <code>zenith:",required"</code>.
    These checks reject missing fields and explicit empty strings; they do not
    enforce numeric ranges or other application rules.
  </p>
  <p>
    Add a <code>Validate() error</code> method to the target struct to check
    application rules after mapping. For the quick-start <code>Config</code>:
  </p>
  <pre><code class="language-go">func (c *Config) Validate() error {
	if c.Port &lt; 1 || c.Port &gt; 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	if c.Timeout &lt;= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	return nil
}</code></pre>
  <p>
    Return errors from validation rather than logging them inside the validator.
    Zenith wraps them as <code>ErrValidation</code> and preserves the cause.
    Use a fresh target when loading: a failed mapping or validation can leave
    the target partially updated. Only publish the configuration after success.
  </p>

  <h3>Reject unknown settings</h3>
  <p>
    Unknown keys are ignored by default. Add <code>zenith.WithStrictMapping()</code>
    to reject them, including unknown keys inside nested structs. Errors identify
    a field path such as <code>database.unknown</code>.
  </p>

  <h2 id="error-handling">Error handling</h2>
  <p>
    Use Go's <code>errors.Is</code> for categories and <code>errors.As</code> for
    structured details. Add <code>"errors"</code> to your imports for this example:
  </p>
  <pre><code class="language-go">var cfg Config
err := zenith.Decode([]byte(`{"name":"Zenith","port":"invalid"}`), "json", &amp;cfg)
if err != nil {
	var configErr *zenith.ConfigError
	if errors.As(err, &amp;configErr) {
		fmt.Printf("kind=%v field=%s reason=%s\n",
			configErr.ErrorKind(), configErr.FieldPath(), configErr.ErrorReason())
	}
	if errors.Is(err, zenith.ErrInvalidValue) {
		fmt.Println("Check the type and value of the reported setting.")
	} else {
		log.Fatal(err)
	}
}</code></pre>
  <table>
    <thead><tr><th>Error category</th><th>Meaning</th></tr></thead>
    <tbody>
      <tr><td><code>ErrMissingExtension</code>, <code>ErrUnsupportedFormat</code></td><td>No file extension or no registered codec.</td></tr>
      <tr><td><code>ErrReadFile</code></td><td>The file could not be read.</td></tr>
      <tr><td><code>ErrDecode</code>, <code>ErrEncode</code></td><td>Parsing or serialization failed.</td></tr>
      <tr><td><code>ErrInvalidTarget</code>, <code>ErrInvalidValue</code></td><td>An invalid target or a failed field conversion.</td></tr>
      <tr><td><code>ErrUnknownField</code>, <code>ErrRequiredField</code></td><td>A strict-mapping or required-field check failed.</td></tr>
      <tr><td><code>ErrValidation</code></td><td>The target's Validate method returned an error.</td></tr>
      <tr><td><code>ErrRegistry</code></td><td>Invalid codec registration, such as an empty format or a nil codec.</td></tr>
    </tbody>
  </table>
  <p>
    <code>ConfigError</code> exposes <code>ErrorKind()</code>, <code>FieldPath()</code>,
    <code>FormatName()</code>, <code>ErrorReason()</code>, and <code>Cause()</code>.
    Not every error populates every detail. The corresponding public interfaces
    are <code>Kinded</code>, <code>FieldPathed</code>, <code>Formatted</code>,
    <code>Reasoned</code>, and <code>Caused</code>.
  </p>

  <h2 id="codecs-and-registry">Codecs and registry</h2>
  <h3>Work directly with maps</h3>
  <p>
    The public <code>encoding</code> package provides lower-level decoders and
    encoders. Add this import alongside the quick-start imports:
  </p>
  <pre><code class="language-go">import zenithencoding "github.com/maneeshaindrachapa/zenith/encoding"</code></pre>
  <pre><code class="language-go">decoder, err := zenithencoding.DecoderFor("yaml")
if err != nil {
	log.Fatal(err)
}
var values map[string]any
if err := decoder.Decode([]byte("name: Zenith\nport: 8080"), &amp;values); err != nil {
	log.Fatal(err)
}

encoder, err := zenithencoding.EncoderFor("json")
if err != nil {
	log.Fatal(err)
}
data, err := encoder.Encode(values)
if err != nil {
	log.Fatal(err)
}
fmt.Println(string(data))</code></pre>
  <p>
    Pass a non-nil map pointer to a decoder. Encoding support depends on the
    format; for example, dotenv accepts valid environment-style keys and string
    values only.
  </p>

  <h3>Register a format</h3>
  <p>
    Implement <code>encoding.Codec</code> for a new parser and register it before
    loading. A codec has these methods:
  </p>
  <pre><code class="language-go">type Codec interface {
	Encode(map[string]any) ([]byte, error)
	Decode([]byte, *map[string]any) error
}</code></pre>
  <p>To reuse an existing codec under a new format name:</p>
  <pre><code class="language-go">codec, err := zenithencoding.CodecFor("json")
if err != nil {
	log.Fatal(err)
}
if err := zenithencoding.Register("app", codec); err != nil {
	log.Fatal(err)
}

var cfg Config
if err := zenith.Decode([]byte(`{"name":"Zenith"}`), "app", &amp;cfg); err != nil {
	log.Fatal(err)
}
fmt.Println(cfg.Name)</code></pre>
  <p>
    Files ending in <code>.app</code> can now use <code>zenith.Load</code>.
    <code>RegisteredFormats()</code> returns a sorted snapshot of registered names.
    Registering an existing name replaces its codec. All <code>Registry</code>
    values share the same registry; they are not isolated instances.
  </p>
  <p>
    Registration, lookup, and format enumeration are safe for concurrent use.
    Custom codecs must synchronize their own mutable state. Do not concurrently
    load into the same target struct without application-level synchronization.
  </p>

  <h2 id="compatibility">Compatibility</h2>
  <ul>
    <li><strong>Minimum Go:</strong> 1.26.1, declared in <a href="go.mod">go.mod</a>.</li>
    <li><strong>CI coverage:</strong> Linux with the Go version from go.mod. Other operating systems and newer Go versions are not covered by a CI matrix.</li>
    <li><strong>Before 1.0:</strong> minor releases may change the public API; patch releases are intended for compatible fixes.</li>
    <li><strong>From 1.0:</strong> semantic versioning requires a major release for breaking public API changes, a minor release for compatible features, and a patch release for compatible fixes.</li>
  </ul>
  <p>
    Pin a released version in your application's go.mod and review release notes
    before upgrading. Zenith does not provide file watching, automatic reloads,
    configuration-source merging, or process-environment overrides.
  </p>

  <h2 id="contributing">Contributing</h2>
  <p>After cloning, enable the local commit-message hook once:</p>
  <pre><code class="language-sh">make setup-hooks</code></pre>
  <p>
    Use Conventional Commits such as <code>feat: add config loader</code> or
    <code>fix(mapper): reject invalid values</code>. Scopes are optional; ticket
    IDs are not required. Use <code>!</code> before the colon for breaking changes.
    Git-generated merge, revert, and autosquash messages are accepted.
  </p>
  <table>
    <thead><tr><th>Command</th><th>Purpose</th></tr></thead>
    <tbody>
      <tr><td><code>make test</code></td><td>Run all Go tests, including fuzz seeds.</td></tr>
      <tr><td><code>make test-hooks</code></td><td>Check the commit-message hook.</td></tr>
      <tr><td><code>go test -race ./...</code></td><td>Detect data races, including concurrent registry access.</td></tr>
      <tr><td><code>go vet ./...</code></td><td>Run Go static analysis.</td></tr>
      <tr><td><code>make coverage</code></td><td>Generate coverage.out and fail below 90% exact statement coverage.</td></tr>
      <tr><td><code>make fuzz</code></td><td>Fuzz each of the four parsers for 10 seconds with two workers.</td></tr>
      <tr><td><code>make fuzz FUZZ_TIME=1m</code></td><td>Run a longer local fuzz campaign.</td></tr>
    </tbody>
  </table>
  <p>
    <a href="zenith.go">zenith.go</a> wires the public API to the loader,
    file reader, registry, and mapper. The use case lives in
    <a href="internal/app/config">internal/app/config</a>; interfaces live in
    <a href="internal/ports">internal/ports</a>; implementations live in
    <a href="internal/adapters">internal/adapters</a>.
  </p>

