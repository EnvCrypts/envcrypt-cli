# Getting Started

Welcome to EnvCrypt CLI! This guide will help you install the CLI, create an account, and set up your first encrypted project.

## 1. Installation

### Automated Install (Recommended)

Run the following command to install the latest version. The installer verifies the download against the release's checksums.

```bash
curl -fsSL https://envcrypt.vijayvenkatj.in/install.sh | bash
```

To install a specific version, pass its tag:

```bash
curl -fsSL https://envcrypt.vijayvenkatj.in/install.sh | bash -s -- v1.9.1
```

### Prebuilt Binaries

Download the latest release for your platform from the [Releases](https://github.com/envcrypts/envcrypt-cli/releases) page.

### Building From Source

Requires Go 1.24+:

```bash
git clone https://github.com/envcrypts/envcrypt-cli.git
cd envcrypt-cli
go build -o envcrypt .
```

Move the `envcrypt` binary to a directory in your system `$PATH`.

## 2. Account Setup

To use EnvCrypt, you need to register an account. This generates a local X25519 keypair and securely stores the private key in your OS keyring.

```bash
# Register a new account, this also logs you in
envcrypt register

# Log in on another machine
envcrypt login
```

`register` prints a **recovery key** once. Store it somewhere safe: it is the only way back into your account if you forget your password (`envcrypt recover`).

### Self-Hosted Servers

`register` and `login` ask for a custom backend URL and remember it. In scripts and CI, set it with an environment variable instead:

```bash
export ENVCRYPT_API_BASE_URL=https://envcrypt.example.com
```

## 3. Create a Project

Initialize a new project. You become the admin and the Project Root Key (PRK) is generated and wrapped for you locally. If the project name is omitted, it defaults to the current git repository name.

```bash
envcrypt create my-app
```

## 4. Push Secrets

Encrypt and upload your local `.env` file to the server. The server receives only ciphertext.

```bash
# Push to 'dev' environment
envcrypt push my-app --env dev --env-file .env
```

## 5. Pull Secrets

Decrypt and retrieve secrets on another machine or in production.

```bash
# Pull 'dev' secrets to a local .env file
envcrypt pull my-app --env dev
```

You're now ready to use EnvCrypt! See the [CLI Guide](cli-guide.md) for a full list of commands.
