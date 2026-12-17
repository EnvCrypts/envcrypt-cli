# CLI Guide

This document provides an overview of the most commonly used `envcrypt` commands. Run any command with `--help` to see all of its flags.

Leave out a project or environment and the CLI lets you pick one: type to filter, enter to select. In scripts, pass every value as an argument or flag.

## Global Flags

- `--json`: Print results as JSON. Errors are JSON too, with a `code` to check in scripts.
- `--quiet`: Print only results and errors.
- `--no-color`: Disable colors. Setting `NO_COLOR` does the same.
- `--no-table`: Print plain columns instead of a bordered table.

Results go to stdout and everything else goes to stderr, so `envcrypt list | grep prod` works as expected.

## Basic Commands

### `envcrypt register`
Create a new EnvCrypt user and cryptographic identity. Generates an X25519 keypair, logs you in and prints your recovery key once.

### `envcrypt login`
Authenticate and unlock your EnvCrypt session.

### `envcrypt logout`
End your EnvCrypt session and remove your private key from this device.

### `envcrypt recover`
Set a new password using your recovery key.

### `envcrypt status`
Check that your session still works and show which server you are using.

### `envcrypt whoami`
Show the current authenticated user identity.

## Project Management

### `envcrypt create [project-name]`
Create a new project. Generates a new random Project Root Key (PRK). If left blank, defaults to the git repository name.

### `envcrypt list`
List all projects you have access to.

### `envcrypt delete <project-name>`
Delete a project permanently (admin only).

### `envcrypt rotate [project-name]`
Replace the Project Root Key (PRK) and re-wrap every Data Encryption Key (DEK) with it (admin only). Run this after revoking someone.

### `envcrypt audit project [project-name]`
View detailed project-level audit logs for all security and management events.
Examples:
```bash
envcrypt audit project my-app
envcrypt audit project my-app --action env.pull --status failure
```

### `envcrypt snapshot export [project-name]` and `envcrypt snapshot import [new-project-name]`
Back up a project to an encrypted JSON file, and restore it as a new project. You become the admin of the copy, and everyone else in the snapshot keeps access as a member.

## Environment Variable Operations

### `envcrypt push [project-name] --env <env-name> --env-file <path>`
Encrypt and upload environment variables from a local file. If `[project-name]` is left blank, the selector defaults to the git repository name.
Example:
```bash
envcrypt push my-app --env prod --env-file .env.prod
```

### `envcrypt pull [project-name] --env <env-name>`
Download and decrypt environment variables to your local machine. If `[project-name]` is left blank, the selector defaults to the git repository name. Use `--yes` to overwrite an existing file without being asked.

### `envcrypt run [project-name] [env-name] [--] <command> [args...]`
Run a command with secrets injected at runtime. If `[project-name]` is left blank, the selector defaults to the git repository name.
Examples:
```bash
envcrypt run my-app prod -- npm start
envcrypt run --project my-app --env prod npm start
envcrypt run --env prod --env-file .env.local -- npm start
```
Options:
- `--env-file`: Merge a local `.env` file before execution. Values from EnvCrypt win.
- `--print`: Print injected keys and exit.

### `envcrypt diff [old_version] [new_version]`
Show which keys were added, removed or changed between two versions. Values stay hidden unless you pass `--show-secrets`.
Example:
```bash
envcrypt diff 1 3 --project my-app --env prod
```

### `envcrypt rollback [version]`
Restore an earlier version of an environment. The history is never rewritten: the old contents are saved as a new version.
Example:
```bash
envcrypt rollback 2 --project my-app --env prod
```

## Access Control

### `envcrypt add [project-name] --email <email>`
Add a user to a project. This decrypts the PRK locally and re-wraps it for the new user's public key.
Example:
```bash
envcrypt add my-app --email colleague@example.com
```

### `envcrypt revoke [project-name] --email <email>`
Revoke a user's access to a project. Follow it with `envcrypt rotate` so the old key can't open new secrets.

### `envcrypt grant [project-name] --email <email>`
Restore access for a user who was revoked.

## Service Roles (CI/CD)

See the [CI/CD Guide](ci-cd.md) for details.
Commands under `envcrypt service-role`:
- `create`: Create a new service role
- `grant`: Grant CI access to a project/env
- `list`: List service roles
- `get`: Show one service role
- `permissions`: View what a service role can access
- `delete`: Delete a service role
