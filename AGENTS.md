# ShortGit contributor rules

- Keep `dg` a thin front-end around the real `git` executable.
- Never store credentials, tokens, private keys, or credential-helper output.
- Never invoke Git through a shell string; use argument arrays with `exec.CommandContext`.
- Do not shadow the `git` executable.
- Do not automatically enable repository hooks for unknown hosts or owners.
- Do not run arbitrary repository-provided bootstrap scripts.
- Keep CI and unit tests independent of network access and GitHub credentials.
- Prefer adding behavior after `--` to mirroring every `git clone` option.
