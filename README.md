# cmam-registry

The app registry for [cmam](https://github.com/cmerk2021/cmam). Each app is
one small TOML manifest in `apps/`, and a GitHub Action regenerates
`index.json` (which the cmam CLI fetches) on every push to `main`.

## Adding an app (~30 seconds)

1. Create `apps/<name>.toml`:

   ```toml
   name = "wgo"
   description = "Watch files and run commands"
   repo = "cmerk2021/wgo"
   ```

   Rules:
   - `name` must match the filename and be lowercase `[a-z0-9-]+`.
   - `description` and `repo` must be non-empty; `repo` is `owner/name`.
   - Keep values as simple single-line `key = "string"` pairs.
   - Optional [lifecycle hooks](#lifecycle-hooks) must be at most 4096 bytes
     and contain no NUL byte.

2. Open a PR (or push to `main`). On PRs the `index` workflow only validates
   and tests; on `main` it also commits the regenerated `index.json`. If
   validation fails, the workflow fails and `index.json` is left untouched.

The app's repository must publish releases with the CMAM asset convention —
see `templates/app-release/` in the cmam repo.

`apps/example.toml` is a template and is excluded from the index.

## Lifecycle hooks

A manifest may declare optional shell commands that cmam runs around
install, update and uninstall. A typical use is a GUI app writing a
`.desktop` file on install and removing it on uninstall.

| Key              | Runs                                                     |
| ---------------- | -------------------------------------------------------- |
| `pre_install`    | before a fresh install's binary is placed                |
| `post_install`   | after a fresh install is recorded                        |
| `pre_update`     | before an installed app is moved to a different version  |
| `post_update`    | after that update is recorded                            |
| `pre_uninstall`  | before the binary is removed                             |
| `post_uninstall` | after the binary and state are removed                   |

```toml
post_install   = "mkdir -p ~/.local/share/applications && printf '[Desktop Entry]\\nType=Application\\nName=Foo\\nExec=%s\\n' \"$CMAM_BIN_PATH\" > ~/.local/share/applications/foo.desktop"
post_uninstall = "rm -f ~/.local/share/applications/foo.desktop"
```

Format:
- Each value is one string: a single command line run with `sh -c`. Chain
  commands with `&&` or `;`, or put `\n` escapes inside the TOML basic string.
- Hooks must be on a single line (no multi-line strings), at most 4096 bytes,
  with no NUL byte. In a basic string `\\n` is a literal backslash-n (which
  `printf` turns into a newline) and `\"` is a quote.
- In `index.json` they appear as flat fields on the app object and are
  omitted when empty.

Semantics:
- Installing a not-installed app runs `pre_install`/`post_install`. Moving an
  installed app to a different version (`cmam update`, or
  `cmam install app@ver`) runs `pre_update`/`post_update`. `cmam uninstall`
  runs `pre_uninstall`/`post_uninstall`, using the hooks recorded at install
  time, so uninstall works offline.
- Pre hooks run after download and checksum verification, right before the
  binary is swapped in. A failing pre hook aborts the action and changes
  nothing. A failing post hook only prints a warning.
- Hooks run in `$HOME`, with no stdin, a 5 minute timeout and the user's
  privileges. Output is shown after the step.
- Environment: `CMAM_ACTION` (`install|update|uninstall`), `CMAM_HOOK` (the
  key name), `CMAM_APP`, `CMAM_VERSION` (target version; the installed version
  on uninstall), `CMAM_PREVIOUS_VERSION` (update only), `CMAM_BIN_DIR`, and
  `CMAM_BIN_PATH` (`$CMAM_BIN_DIR/<app>`; absent before `pre_install` and
  after uninstall).
- Users can skip all hooks with `--no-hooks`; `cmam info <app>` lists an
  app's hooks.

**Trust note:** hooks run arbitrary shell as the installing user. PRs that add
or change hooks deserve the same scrutiny as code. Keep hooks small and
idempotent, and make `post_uninstall` undo whatever `post_install` did.

## Layout

```
apps/<name>.toml          one manifest per app
index.json                generated — do not edit by hand
tools/genindex/           validator + index generator + tests (stdlib only)
.github/workflows/index.yml
```

Regenerate locally with:

```sh
go run ./tools/genindex
```
