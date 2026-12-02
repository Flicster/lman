package domain

import "regexp"

// Names and flags spelled the same way in the catalog and the install classifier.
const (
	flagVersion  = "--version"
	flagHelp     = "--help"
	flagDashHelp = "-help"

	toolPython  = "python"
	toolPython3 = "python3"
	toolNode    = "node"
	toolJava    = "java"
	toolRustc   = "rustc"
	toolRustup  = "rustup"
	toolRuby    = "ruby"
	toolPHP     = "php"
	toolGCC     = "gcc"
	toolClang   = "clang"
	toolGXX     = "g++"
	toolCPP     = "c++"
	toolClangXX = "clang++"
	toolDotnet  = "dotnet"
	toolVBC     = "vbc"

	mgrNVM   = "nvm"
	mgrFNM   = "fnm"
	mgrScoop = "scoop"
	mgrSnap  = "snap"
)

// Catalog returns the programming languages Lman knows. Markup languages are out of scope.
func Catalog() []Definition {
	return []Definition{
		{
			ID:             "go",
			Name:           "Go",
			Aliases:        []string{"golang"},
			Primaries:      []string{"go"},
			BinaryGlob:     "go*",
			Binary:         regexp.MustCompile(`^go$`),
			VersionArgs:    []string{"version"},
			VersionPattern: regexp.MustCompile(`go version go(\d+\.\d+(?:\.\d+)?(?:(?:rc|beta)\d+)?)`),
			VersionPrefix:  "go",
			Tools:          []string{"go", "gofmt"},
			Search: []string{
				"/usr/local/go/bin/go",
				"/usr/lib/go-*/bin/go",
				"~/sdk/go*/bin/go",
				"{brew}/Cellar/go/*/bin/go",
				"{brew}/Cellar/go@*/*/bin/go",
				"~/.asdf/installs/golang/*/go/bin/go",
				"~/.local/share/mise/installs/go/*/bin/go",
				"{programfiles}/Go/bin/go",
				"~/scoop/apps/go/*/bin/go",
			},
			Hints: []Hint{
				{Tool: "go", Purpose: "build, run and test code; go mod manages modules"},
				{Tool: "go install", Purpose: "installs tools into GOBIN"},
				{Tool: "gofmt", Purpose: "formats source code"},
			},
			EnvVars:    []string{"GOROOT", "GOPATH", "GOBIN", "GOPROXY", "GOPRIVATE", "GOFLAGS", "GOTOOLCHAIN"},
			EnvArgs:    []string{"env", "-json"},
			ManualArgs: []string{"help"},
			DocsURL:    "https://go.dev/doc/",
		},
		{
			ID:             toolPython,
			Name:           "Python",
			Aliases:        []string{"py", toolPython3},
			Primaries:      []string{toolPython3, toolPython},
			BinaryGlob:     "python*",
			Binary:         regexp.MustCompile(`^python(3(\.\d+)?)?$`),
			VersionArgs:    []string{flagVersion},
			VersionPattern: regexp.MustCompile(`Python (\d+\.\d+\.\d+\S*)`),
			Tools:          []string{toolPython3, toolPython, "pip3", "pip"},
			Search: []string{
				"~/.pyenv/versions/*/bin/python3",
				"{brew}/Cellar/python@*/*/bin/python3.*",
				"/Library/Frameworks/Python.framework/Versions/*/bin/python3",
				"/Library/Developer/CommandLineTools/usr/bin/python3",
				"~/.local/share/uv/python/*/bin/python3",
				"~/.asdf/installs/python/*/bin/python3",
				"~/.local/share/mise/installs/python/*/bin/python3",
				"{localappdata}/Programs/Python/Python*/python",
			},
			DarwinStubs: []string{"/usr/bin/python3"},
			Hints: []Hint{
				{Tool: toolPython3, Purpose: "runs the interpreter and scripts"},
				{Tool: "pip", Purpose: "installs packages into the current environment"},
				{Tool: "uv", Purpose: "manages projects, virtual environments and Python versions"},
				{Tool: "uvx", Purpose: "runs Python tools without installing them"},
			},
			EnvVars:    []string{"PYTHONPATH", "PYTHONHOME", "PYTHONSTARTUP", "PYTHONDONTWRITEBYTECODE", "VIRTUAL_ENV", "PIP_INDEX_URL"},
			ManualArgs: []string{flagHelp},
			DocsURL:    "https://docs.python.org/3/",
		},
		{
			ID:             "javascript",
			Name:           "JavaScript",
			Aliases:        []string{"js", toolNode, "nodejs"},
			Primaries:      []string{toolNode},
			BinaryGlob:     "node*",
			Binary:         regexp.MustCompile(`^node$`),
			VersionArgs:    []string{flagVersion},
			VersionPattern: regexp.MustCompile(`v(\d+\.\d+\.\d+)`),
			VersionPrefix:  "v",
			Tools:          []string{toolNode, "npm", "npx", "corepack"},
			Search: []string{
				"~/.nvm/versions/node/*/bin/node",
				"{brew}/Cellar/node/*/bin/node",
				"{brew}/Cellar/node@*/*/bin/node",
				"~/.volta/tools/image/node/*/bin/node",
				"~/.local/share/fnm/node-versions/*/installation/bin/node",
				"~/Library/Application Support/fnm/node-versions/*/installation/bin/node",
				"~/.asdf/installs/nodejs/*/bin/node",
				"~/.local/share/mise/installs/node/*/bin/node",
				"{programfiles}/nodejs/node",
				"{appdata}/nvm/*/node",
			},
			Hints: []Hint{
				{Tool: toolNode, Purpose: "runs JavaScript outside the browser"},
				{Tool: "npm", Purpose: "installs packages and runs package.json scripts"},
				{Tool: "npx", Purpose: "runs a package binary without installing it globally"},
			},
			EnvVars:    []string{"NODE_PATH", "NODE_OPTIONS", "NODE_ENV", "NPM_CONFIG_PREFIX", "NPM_CONFIG_REGISTRY", "NVM_DIR"},
			ManualArgs: []string{flagHelp},
			DocsURL:    "https://nodejs.org/docs/latest/api/",
		},
		{
			ID:             toolJava,
			Name:           "Java",
			Aliases:        []string{"jdk"},
			Primaries:      []string{toolJava},
			BinaryGlob:     "java*",
			Binary:         regexp.MustCompile(`^java$`),
			VersionArgs:    []string{"-version"},
			VersionPattern: regexp.MustCompile(`version "([^"]+)"`),
			Tools:          []string{toolJava, "javac", "jar", "jshell", "javadoc", "keytool"},
			Search: []string{
				"/Library/Java/JavaVirtualMachines/*/Contents/Home/bin/java",
				"{brew}/Cellar/openjdk/*/libexec/openjdk.jdk/Contents/Home/bin/java",
				"{brew}/Cellar/openjdk@*/*/libexec/openjdk.jdk/Contents/Home/bin/java",
				"/usr/lib/jvm/*/bin/java",
				"~/.sdkman/candidates/java/*/bin/java",
				"~/.asdf/installs/java/*/bin/java",
				"~/.local/share/mise/installs/java/*/bin/java",
				"{programfiles}/Java/*/bin/java",
				"{programfiles}/Eclipse Adoptium/*/bin/java",
				"{programfiles}/Microsoft/jdk-*/bin/java",
			},
			DarwinStubs: []string{"/usr/bin/java", "/usr/bin/javac"},
			Hints: []Hint{
				{Tool: toolJava, Purpose: "runs applications and .jar files"},
				{Tool: "javac", Purpose: "compiles sources"},
				{Tool: "jshell", Purpose: "interactive shell"},
				{Tool: "mvn / gradle", Purpose: "build tools installed separately"},
			},
			EnvVars:    []string{"JAVA_HOME", "JDK_JAVA_OPTIONS", "JAVA_TOOL_OPTIONS", "CLASSPATH"},
			ManualArgs: []string{flagDashHelp},
			DocsURL:    "https://docs.oracle.com/en/java/",
		},
		{
			ID:             "rust",
			Name:           "Rust",
			Primaries:      []string{toolRustc},
			BinaryGlob:     "rustc*",
			Binary:         regexp.MustCompile(`^rustc$`),
			VersionArgs:    []string{flagVersion},
			VersionPattern: regexp.MustCompile(`rustc (\d+\.\d+\.\d+\S*)`),
			Tools:          []string{toolRustc, "cargo", "rustdoc", "rustfmt", "cargo-clippy", "clippy-driver"},
			Search: []string{
				"~/.rustup/toolchains/*/bin/rustc",
				"{brew}/Cellar/rust/*/bin/rustc",
			},
			Hints: []Hint{
				{Tool: "cargo", Purpose: "builds, tests and manages crates"},
				{Tool: toolRustup, Purpose: "installs and switches toolchains"},
				{Tool: toolRustc, Purpose: "compiler"},
			},
			EnvVars:    []string{"RUSTUP_HOME", "CARGO_HOME", "RUSTUP_TOOLCHAIN", "RUSTFLAGS", "CARGO_TARGET_DIR"},
			ManualArgs: []string{flagHelp},
			DocsURL:    "https://doc.rust-lang.org/",
		},
		{
			ID:             toolRuby,
			Name:           "Ruby",
			Primaries:      []string{toolRuby},
			BinaryGlob:     "ruby*",
			Binary:         regexp.MustCompile(`^ruby$`),
			VersionArgs:    []string{flagVersion},
			VersionPattern: regexp.MustCompile(`ruby (\d+\.\d+\.\d+)`),
			Tools:          []string{toolRuby, "gem", "irb", "bundle", "bundler", "erb"},
			Search: []string{
				"~/.rbenv/versions/*/bin/ruby",
				"~/.rubies/*/bin/ruby",
				"{brew}/Cellar/ruby/*/bin/ruby",
				"{brew}/Cellar/ruby@*/*/bin/ruby",
				"~/.asdf/installs/ruby/*/bin/ruby",
				"~/.local/share/mise/installs/ruby/*/bin/ruby",
			},
			Hints: []Hint{
				{Tool: "gem", Purpose: "installs gems"},
				{Tool: "bundle", Purpose: "installs project dependencies from Gemfile"},
				{Tool: "irb", Purpose: "interactive console"},
			},
			EnvVars:    []string{"GEM_HOME", "GEM_PATH", "RUBYOPT", "RUBYLIB", "BUNDLE_PATH"},
			ManualArgs: []string{flagHelp},
			DocsURL:    "https://www.ruby-lang.org/en/documentation/",
		},
		{
			ID:             toolPHP,
			Name:           "PHP",
			Primaries:      []string{toolPHP},
			BinaryGlob:     "php*",
			Binary:         regexp.MustCompile(`^php(\d+(\.\d+)?)?$`),
			VersionArgs:    []string{flagVersion},
			VersionPattern: regexp.MustCompile(`PHP (\d+\.\d+\.\d+\S*)`),
			Tools:          []string{toolPHP, "pecl", "pear", "phpize"},
			Search: []string{
				"{brew}/Cellar/php/*/bin/php",
				"{brew}/Cellar/php@*/*/bin/php",
				"~/.asdf/installs/php/*/bin/php",
			},
			Hints: []Hint{
				{Tool: "composer", Purpose: "manages project dependencies"},
				{Tool: "pecl", Purpose: "installs extensions"},
				{Tool: "php -S", Purpose: "built-in development web server"},
			},
			EnvVars:    []string{"PHPRC", "PHP_INI_SCAN_DIR", "COMPOSER_HOME"},
			ManualArgs: []string{flagHelp},
			DocsURL:    "https://www.php.net/docs.php",
		},
		{
			ID:             "c",
			Name:           "C",
			Aliases:        []string{toolGCC, toolClang},
			Primaries:      []string{toolGCC, toolClang, "cc"},
			BinaryGlob:     "gcc*",
			Globs:          []string{"clang*", "cc*"},
			Binary:         regexp.MustCompile(`^(gcc|clang|cc)(-[\d.]+)?$`),
			VersionArgs:    []string{flagVersion},
			VersionPattern: regexp.MustCompile(`(\d+\.\d+\.\d+)`),
			Tools:          []string{toolGCC, toolClang, "cc"},
			Search: []string{
				"{brew}/Cellar/gcc/*/bin/gcc-*",
				"{brew}/Cellar/llvm/*/bin/clang",
				"/usr/lib/llvm-*/bin/clang",
				"{programfiles}/LLVM/bin/clang",
				"~/scoop/apps/gcc/*/bin/gcc",
				"~/scoop/apps/llvm/*/bin/clang",
			},
			Hints: []Hint{
				{Tool: toolGCC, Purpose: "GNU compiler"},
				{Tool: toolClang, Purpose: "LLVM compiler, the default on macOS"},
				{Tool: "make", Purpose: "builds projects from a Makefile"},
			},
			EnvVars:    []string{"CC", "CFLAGS", "CPATH", "C_INCLUDE_PATH", "LIBRARY_PATH"},
			ManualArgs: []string{flagHelp},
			DocsURL:    "https://gcc.gnu.org/onlinedocs/",
		},
		{
			ID:             "cpp",
			Name:           "C++",
			Aliases:        []string{toolCPP, "cplusplus"},
			Primaries:      []string{toolGXX, toolClangXX, toolCPP},
			BinaryGlob:     "g++*",
			Globs:          []string{"clang++*", "c++*"},
			Binary:         regexp.MustCompile(`^(g\+\+|clang\+\+|c\+\+)(-[\d.]+)?$`),
			VersionArgs:    []string{flagVersion},
			VersionPattern: regexp.MustCompile(`(\d+\.\d+\.\d+)`),
			Tools:          []string{toolGXX, toolClangXX, toolCPP},
			Search: []string{
				"{brew}/Cellar/gcc/*/bin/g++-*",
				"{brew}/Cellar/llvm/*/bin/clang++",
				"/usr/lib/llvm-*/bin/clang++",
				"{programfiles}/LLVM/bin/clang++",
				"~/scoop/apps/gcc/*/bin/g++",
				"~/scoop/apps/llvm/*/bin/clang++",
			},
			Hints: []Hint{
				{Tool: toolGXX, Purpose: "GNU compiler"},
				{Tool: toolClangXX, Purpose: "LLVM compiler"},
				{Tool: "cmake", Purpose: "generates build files"},
			},
			EnvVars:    []string{"CXX", "CXXFLAGS", "CPLUS_INCLUDE_PATH"},
			ManualArgs: []string{flagHelp},
			DocsURL:    "https://en.cppreference.com/",
		},
		{
			ID:             "csharp",
			Name:           "C#",
			Aliases:        []string{"cs", "csharp", toolDotnet},
			Primaries:      []string{toolDotnet},
			BinaryGlob:     "dotnet*",
			Binary:         regexp.MustCompile(`^dotnet$`),
			VersionArgs:    []string{flagVersion},
			VersionPattern: regexp.MustCompile(`(\d+\.\d+\.\d+\S*)`),
			Tools:          []string{toolDotnet},
			Search: []string{
				"~/.dotnet/dotnet",
				"/usr/local/share/dotnet/dotnet",
				"/usr/share/dotnet/dotnet",
				"{brew}/Cellar/dotnet/*/bin/dotnet",
				"{brew}/Cellar/dotnet@*/*/bin/dotnet",
				"~/.asdf/installs/dotnet/*/dotnet",
				"~/.local/share/mise/installs/dotnet/*/bin/dotnet",
				"{programfiles}/dotnet/dotnet",
				"~/scoop/apps/dotnet-sdk/*/bin/dotnet",
			},
			Hints: []Hint{
				{Tool: toolDotnet, Purpose: "builds, runs and tests projects"},
				{Tool: "dotnet new", Purpose: "creates a project"},
				{Tool: "nuget", Purpose: "package manager used by dotnet restore"},
			},
			EnvVars:    []string{"DOTNET_ROOT", "DOTNET_CLI_HOME", "NUGET_PACKAGES", "DOTNET_ROLL_FORWARD"},
			ManualArgs: []string{flagHelp},
			DocsURL:    "https://learn.microsoft.com/dotnet/csharp/",
		},
		{
			ID:             "vb",
			Name:           "Visual Basic",
			Aliases:        []string{"vb", "vbnet", "visualbasic"},
			Primaries:      []string{toolVBC, "vbnc"},
			BinaryGlob:     "vbc*",
			Globs:          []string{"vbnc*"},
			Binary:         regexp.MustCompile(`^(vbc|vbnc)(\.dll)?$`),
			VersionArgs:    []string{flagDashHelp},
			VersionPattern: regexp.MustCompile(`[Vv]ersion (\d+\.\d+\.\d+)`),
			PathVersion:    regexp.MustCompile(`sdk/(\d+\.\d+\.\d+[^/]*)/`),
			Tools:          []string{toolVBC, "vbnc"},
			Search: []string{
				"~/.dotnet/sdk/*/Roslyn/bincore/vbc.dll",
				"/usr/local/share/dotnet/sdk/*/Roslyn/bincore/vbc.dll",
				"/usr/share/dotnet/sdk/*/Roslyn/bincore/vbc.dll",
				"{programfiles}/dotnet/sdk/*/Roslyn/bincore/vbc.dll",
				"{programfiles}/Microsoft Visual Studio/*/MSBuild/Current/Bin/Roslyn/vbc.exe",
			},
			Hints: []Hint{
				{Tool: toolVBC, Purpose: "Visual Basic compiler; the .NET SDK ships it next to C#"},
				{Tool: "dotnet build", Purpose: "builds a Visual Basic project"},
			},
			EnvVars:    []string{"DOTNET_ROOT", "NUGET_PACKAGES"},
			ManualArgs: []string{flagDashHelp},
			DocsURL:    "https://learn.microsoft.com/dotnet/visual-basic/",
		},
	}
}
