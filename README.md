# 🌱 Growkit

A CLI tool for automating new local git repositories from starter templates.

Growkit streamlines the process of creating new projects by:
- Creating a new directory with your project name
- Initializing a git repository
- Setting up a remote connection to your starter template
- Creating properly configured `starter` and `develop` branches

## Installation

### Homebrew (macOS and Linux)

```sh
brew install YOUR_GITHUB_USERNAME/tap/growkit
```

### Download Binary

Download the latest binary for your platform from the [Releases](https://github.com/YOUR_GITHUB_USERNAME/growkit/releases) page.

### Build from Source

```sh
go install github.com/YOUR_GITHUB_USERNAME/growkit@latest
```

Or clone and build:

```sh
git clone https://github.com/YOUR_GITHUB_USERNAME/growkit.git
cd growkit
go build -o growkit .
```

## Usage

### Configuration

Growkit needs to know where your starter template repository is located. You can configure this in two ways:

**Option 1: Environment Variable (recommended)**

```sh
export GROWKIT_STARTER_REPO=https://github.com/yourorg/starter-template.git
```

Add this to your `~/.bashrc`, `~/.zshrc`, or equivalent.

**Option 2: Command Line Flag**

```sh
growkit -starter-repo=https://github.com/yourorg/starter-template.git
```

The command line flag takes precedence over the environment variable.

### Creating a New Repository

Simply run:

```sh
growkit
```

You'll be prompted to enter a name for your new repository. Growkit will then:

1. Create a new directory with that name
2. Initialize a git repository
3. Add your starter template as a remote called `starter`
4. Fetch the `develop` branch from the starter template
5. Create a local `starter` branch tracking `starter/develop`
6. Create and checkout a local `develop` branch based on `starter`

### Other Options

```sh
# Show version information
growkit -version

# Show help
growkit -h
```

## How It Works

After running Growkit, your new repository will have:

- **`starter` remote**: Points to your starter template repository
- **`starter` branch**: Tracks the `develop` branch of the starter remote (for pulling updates)
- **`develop` branch**: Your working branch, initially based on the starter

### Updating from Starter Template

To pull updates from your starter template into an existing project:

```sh
git checkout starter
git pull
git checkout develop
git merge starter
```

## Development

### Prerequisites

- Go 1.21 or later
- Git

### Building

```sh
go build -o growkit .
```

### Testing Locally

```sh
# Test with a starter repo
./growkit -starter-repo=https://github.com/example/starter.git
```

### Releasing

Releases are automated via GitHub Actions and GoReleaser. To create a new release:

```sh
git tag v1.0.0
git push origin v1.0.0
```

This will trigger the release workflow, which will:
- Build binaries for Linux, macOS (Intel & ARM), and Windows
- Create a GitHub Release with the binaries
- Update the Homebrew tap formula

## License

MIT License - see [LICENSE](LICENSE) for details.