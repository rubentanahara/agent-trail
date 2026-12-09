# agent-trail

A terminal UI that shows, live, everything Claude Code, OpenAI Codex CLI and GitHub Copilot CLI do in a git repository: prompts, replies, tool calls and their results, permissions, hooks, subagents, token usage, cost, and whether each session is still running.

It reads the transcripts each CLI already writes to disk. Nothing has to be configured in the agents.

```
╭────────────────────────────────────╮╭────────────────────────────────────────────────────────────────────────────────╮
│Sessions (3)                        ││Events: Fix login redirect (10) · ● running · waiting for you · auto-scroll     │
│  All sessions                 11 ev││10-23 07:14:45 claude               user       $0.45 fix the login redirect     │
│▶ ▾ ◐ Fix login redir…   9m    $2.35││10-23 07:14:47 claude               usage      claude-opus-5-5 in 41.2k (cache …│
│  └ ✓ Find redirect h…   9m    $0.03││10-23 07:14:49 claude               tool       Bash command: make check         │
│    ◌ Write migration…   9m        —││10-23 07:14:54 claude               result     FAILED exit 2 error CS1513: } ex…│
│                                    ││10-23 07:14:57 Find redirect handl… tool       Grep pattern: redirect path: src/│
│                                    ││10-23 07:14:59 Find redirect handl… usage      claude-opus-5-5 in 41.2k (cache …│
│                                    ││10-23 07:15:05 claude               assistant  The build fails because the call…│
│                                    ││10-23 07:15:25 claude               user       $1.87 now add a test for the exp…│
│                                    ││10-23 07:15:29 claude               usage      claude-opus-5-5 in 41.2k (cache …│
│                                    ││10-23 07:15:35 claude               edit       Edit file_path: src/auth/login_t…│
│                                    ││                                                                                │
│                                    ││                                                                                │
╰────────────────────────────────────╯╰────────────────────────────────────────────────────────────────────────────────╯
╭────────────────────────────────────╮╭────────────────────────────────────────────────────────────────────────────────╮
│Session af572da6                    ││Detail (r: raw JSON)                                                            │
│Name      Fix login redirect        ││no event selected                                                               │
│State     running · waiting for you…││                                                                                │
│Cost      ~$2.32 API-equivalent     ││                                                                                │
│Turns     2 prompts · costliest $1.…││                                                                                │
│Limits    context 18%               ││                                                                                │
│CLI       claude                    ││                                                                                │
│Agents    1 (0 running) · with agen…││                                                                                │
│Model     claude-opus-5-5           ││                                                                                │
│Branch    fix/login                 ││                                                                                │
│Folder    /work/app                 ││                                                                                │
│Billing   subscription              ││                                                                                │
╰────────────────────────────────────╯╰────────────────────────────────────────────────────────────────────────────────╯
? keys  ↑↓ pick  enter events  c continue  y summary  d files  space fold  x delete  o running only    agent-trail 0.5.0
```

Claude Code is orange, Codex green and Copilot purple. Your own prompts are bold cyan.

- **Live.** Every prompt, reply, tool call and result, with what each prompt cost, which session is waiting for you and how full its context is.
- **Subagents.** Each Claude Code subagent is its own row, named by what it was asked to do, foldable with `space`.
- **Files changed.** `d` lists the files a session edited, with a coloured diff for each.
- **Summary.** `y` asks Claude Haiku for a Markdown summary of a session so far.
- **Needs you.** A bell and desktop notification when a session starts waiting; `w` and `c` jump to its tmux pane.
- **Limits and cost.** The Claude 5-hour and weekly usage windows, per-session cost in API-equivalent dollars, and a stats screen across every repository.

## Install

Download a binary for macOS or Linux from the [releases page](https://github.com/rubentanahara/agent-trail/releases), extract it and put `agent-trail` on your `PATH`.

Or build it with Go 1.26 or newer:

```sh
go install github.com/rubentanahara/agent-trail@latest
```

## Use

Run it inside the repository you want to watch. Outside a git repository it follows every repository:

```sh
agent-trail              # last 2 days of history, then follow live
agent-trail --days 7     # replay 7 days
agent-trail --all        # replay everything
agent-trail --repo ~/src/app
agent-trail --global     # every repository, even inside one
agent-trail --once | grep FAILED   # plain text, no TUI
agent-trail --prices     # the price used for every model in the history
agent-trail --offline    # do not download the price list
agent-trail --icons=false   # no Nerd Font icons
agent-trail --notify=false  # no bell or desktop notification when a session needs you
agent-trail --format=false  # show code in the detail pane as logged, no formatters or linters
agent-trail --version
```

When stdout is not a terminal it prints the history as plain text and exits.

### Icons

Sessions, events and the info box carry small icons for each CLI, agents, git branches and folders. They need a Nerd Font 3.5 or newer. With an older font, or a plain one, run `agent-trail --icons=false`. The screenshot above is shown without them.

### Keys

| Key | Action |
|---|---|
| `1` `2` `3`, `tab`, `shift+tab` | Focus the sessions, events or detail pane |
| `↑` `↓` `j` `k`, `pgup` `pgdown`, `g` `G` | Move. In the sessions pane, moving selects the session whose events are shown |
| `enter` | Sessions: go to its events. Events: go to the detail |
| `/` | Filter the focused pane (see below) |
| `esc` | Clear the focused pane's filter, leave the detail pane, then go back to all sessions |
| `s` | Show only the session of the selected event |
| `a` | Show all sessions |
| `n` | Show or hide noise: Claude Code attachment and system rows, and empty thinking rows. Hidden at start |
| `u` | Show or hide token-usage rows |
| `r` | Detail pane: readable text or the raw JSON record, indented and coloured |
| `F` | Detail pane: formatted code or the original, when a formatter changed it |
| `f` | Turn auto-scroll to the newest event on or off |
| `z` | Zoom the focused pane to the whole screen, or restore the layout. While zoomed, `1` `2` `3` and `tab` switch which pane fills the screen |
| `o` | Sessions pane: show only running sessions, or all again. Codex sessions never show as running (see State) |
| `c` | Continue the selected session in its own CLI, in the folder it ran in: `claude --resume <id>`, `codex resume <id>` or `copilot --resume <id>`. agent-trail returns when you quit the CLI. On a running session inside tmux it jumps to the pane where it runs; outside tmux it says where it runs. On an agent row it opens the parent session |
| `w` | Jump to the session that has waited for you the longest: selects it and, when it runs in tmux, switches to its pane. Press again for the next one, oldest first |
| `y` | Summarize the selected session with Claude Haiku in the detail pane, or go back to the event detail (see Summary) |
| `m` | Show or hide sessions started by a program (see Stats screen). Hidden at start when following every repository |
| `x` | Sessions pane: delete the selected session and its transcript files, after you confirm with `y`. A session is refused while it is running, while a Codex or Copilot turn is open, or if its transcript changed in the last 2 minutes. Agents are deleted with their parent |
| `d` | Open or close the files screen for the selected session and its agents (all listed sessions on the All sessions row): files changed, most recent first, with `+added −removed` and the number of edits. `↑` `↓` pick a file, `tab` or `enter` moves to its diff, `pgup` `pgdown` scroll it, `esc` or `d` closes |
| `t` | Open or close the stats screen (see below) |
| `p` | Open or close the pull requests screen (see below). On a session that has a pull request, it opens on that one |
| `i` | Open or close the issues screen (see Issues screen): the repository's GitHub Project grouped by Status column, with each issue's fields, comments and linked pull requests |
| `space` | Sessions pane: fold or unfold the agents of the selected session. On an agent row it folds its parent and selects it. On the All sessions row it folds every session if any is unfolded, else unfolds every one. Your choice for a session wins over the automatic rule (see Agents) |
| `?` | Open or close the key reference; `esc` also closes it |
| `q` | Quit |

The footer starts with `? keys`, then lists the keys of the focused pane, then the global ones, and drops hints from the right when the window is narrow.

Mouse: the wheel scrolls the pane under the pointer, a click selects a row.

### Filtering

`/` filters whichever pane has focus, and each pane keeps its own filter. The pane title shows the active filter, and `esc` clears it.

| Pane | What `/` does |
|---|---|
| Sessions | Keeps sessions whose name, CLI, model, agent, branch, state or billing match |
| Events | Keeps events whose CLI, agent, kind or text match |
| Detail | Keeps only the lines of the selected event that match your words |

Query syntax, the same in every pane:

| Query | Matches |
|---|---|
| `make chk` | Every word must match, fuzzily: its letters appear in order (`chk` matches `check`). The matched letters are highlighted |
| `'codex` | Exact text |
| `!attachment` | Excludes rows containing the text |

Examples: `'codex 'tool`, `'failed`, `'claude/web-fetch`, `!usage`. In the sessions pane, `running` or `'api` find live sessions or API-billed ones.

### Summary

`y` with a session selected asks Claude Haiku for a summary of that session's conversation so far (Goal, Done, Open, Next) and shows it in the detail pane, rendered as Markdown; `y` again returns to the event detail. Select a session first: with all sessions selected it only says so.

- **What is sent:** the prompts you typed and the assistant's replies in full, from the session and its agents, plus one line per tool call. Tool results, thinking and token usage are not sent. At most about 400 000 characters go out, the most recent part; when the start is cut the summary says so. This includes Codex and Copilot CLI sessions.
- **To whom:** Anthropic, through your own `claude` CLI and its login (your subscription), run as `claude -p --model haiku` with no tools, no session saved and your hooks and plugins switched off for that call. agent-trail has no API key and sends nothing itself.
- **When:** only when you press `y`. A session's summary is kept in memory and shown again until new events arrive in it; it is not written to disk.

### Deleting a session

`x` removes these files, and only after `y`:

| CLI | Removed |
|---|---|
| Claude Code | `~/.claude/projects/<project>/<id>.jsonl` and the `<id>/` folder beside it (subagents, tool results) |
| Codex | the session's `rollout-*.jsonl`. Its name stays in `~/.codex/session_index.jsonl` |
| Copilot CLI | `~/.copilot/session-state/<id>/` |

The deletion is permanent; nothing goes to the trash.

### Stats screen

`t` opens a separate screen with charts across every repository, not only the one you follow. It reads the last 30 days, or the whole history with `--all`, and takes a few seconds the first time.

| Chart | Measure |
|---|---|
| Which CLI you use most | Prompts you typed, with sessions, cost and the share of input tokens read from the prompt cache |
| Which project you work on most | Prompts per git repository, found from each session's working directory |
| Which file types the agents touch | Tool calls that name a file (`file_path`, `notebook_path`, `path`, Codex file changes), by extension |
| Spend | Cost of the current minute, hour, day, week and month, the average per period over the window, and bars for the last 60 minutes, 24 hours and 30 days |
| Tokens your tools saved | Savings that token-saving tools record about themselves (see below) |

Costs use API list prices, so subscription usage is an API-equivalent figure.

Sessions started by a program rather than typed in the interactive CLI are hidden at start, and the header says how many. `a` shows or hides them. Claude Code marks them with an `sdk-*` entrypoint (`claude -p`, the Agent SDK, tools such as claude-mem's observer); Codex marks them with the `exec` source (`codex exec`). Copilot CLI records no such marker, so its sessions are always shown. An average needs at least one full period of history, so it shows `—` until then.

#### Token savings

Only tools that write down what they saved appear, with their own figures:

| Tool | Read from | Per CLI |
|---|---|---|
| [Headroom](https://github.com/headroomlabs-ai/headroom) | `~/.headroom/proxy_savings.json`: Headroom's lifetime total of tokens its compression saved and its dollar estimate, since the date it started counting | No. The summary is not split by client, so it shows as `any CLI` |
| [RTK](https://github.com/rtk-ai/rtk) | `rtk gain --daily --format json`: tokens removed from command output within the stats window | No. RTK does not record which CLI ran a command, so it shows as `any CLI` |

Headroom's total covers its whole history, not the stats window, because its summary keeps too few snapshots to cut a 30-day slice. Its per-request event log does name the client, but it adds up to about ten times the summary, so it is not used.

Output-style tools such as caveman and ponytail record no savings: there is no run without them to compare with, and their own documentation says so. They are not shown.

## What it shows

**Sessions.** One row per session that had activity in the replay window, the most recently active first. Each row shows its state, the time since its last event, and its cost including its agents. The cost is in dollars only, `—` when the model has no price, and red when the session is billed to an API key. The name is the session title the CLI generated or you set, otherwise the first prompt. When following every repository, the row also names the folder the session ran in.

**Files changed.** `d` lists the files a session edited, with lines added and removed and every change as a diff in time order. The screen updates while it is open as new edits arrive. Claude Code: the exact patch it records for each Edit, Write and MultiEdit result, plus the diff of files a Bash command such as `sed -i` modified. Codex: file changes, counted from the content of a new file or from the unified diff Codex records; a change with no diff is listed as `+? −?`. Copilot CLI: the diff stored with each edit and create result.

**Pull requests.** `p` opens the GitHub pull requests of the current repository next to the sessions that wrote them. It needs the [GitHub CLI](https://cli.github.com) installed and signed in (`gh auth login`); agent-trail never reads or stores a token and asks `gh` for everything. It is unavailable when following every repository.

The list has *Needs my review*, *My PRs* and *All open* (up to 100). The detail pane has five tabs, switched with `[` and `]`: Overview, Checks, Comments, Diff and Sessions. A pull request matches a session when its head branch is in the set of branches the session has been on, and the pull request is not from a fork. Session rows show the matching `#N`, and `enter` on the Sessions tab jumps to the session.

| Key | Action |
|---|---|
| `tab`, `1` `2`, `enter` | Switch between the list and the detail |
| `[` `]` | Previous or next tab |
| `R` | Refresh now. The screen also refreshes every 30 seconds while it is open |
| `o` | Open the pull request, or the selected check or comment, in the browser |
| `r` | Comments tab: reply to the thread, or add a comment, in `$VISUAL`, `$EDITOR` or `vi` |
| `e` | Edit your comment, or your pull request title and body |
| `v` | Resolve or unresolve the selected thread |
| `M` | Merge: `s` `m` `r` pick an allowed method, `d` toggles deleting the remote branch, `a` auto-merge when checks are pending, `y` confirms |
| `X` | Close the pull request, after `y` |
| `C` | Check out the pull request branch in this repository (`gh pr checkout`), after `y` |
| `A` | Review: `a` approve, `r` request changes, `c` comment, then your editor, then `y` |
| `L` | Checks tab: read the log of a GitHub Actions check (`a` failed steps or full log, last 5000 lines; `/` search, `n` `N` next match) |
| `E` | Checks tab: re-run a GitHub Actions check, after `y` (`a` for all jobs) |
| | Checks tab: below the PR checks, "Repository runs" lists the latest runs outside pull requests (`main` pushes, tags, schedules); `o` opens one |
| `c` | Diff tab: comment on an added or unchanged line. Comments join your pending review |
| `S` `D` | Submit or discard your pending review (`Pending (N)` shows in the header) |

Every write asks for `y` or opens your editor first, is never retried, and runs one at a time; a failed write keeps your draft file. Merge runs from the temporary directory with `--repo`, so deleting the branch never touches your local worktrees. Each poll costs at most three `gh` calls.

**Agents.** Each Claude Code subagent (a Task or Agent call, foreground or background) gets its own row under the session that started it, named by the description it was given, with its agent type. `●` means it is still running and `✓` that it finished, read from the `.meta.json` Claude Code writes beside each agent transcript. Agents are folded automatically unless their session is running or selected; `space` folds or unfolds a session's agents and overrides that for the session. `▸` marks a folded session and `▾` an unfolded one. Selecting the session shows its events and every agent's; selecting an agent shows only that agent's. Codex and Copilot CLI record their subagents inside the session transcript, so they stay in the parent row and the `Subagents` field.

**Commands.** A leading `cd` into the session's own folder is left out of the event list. The detail keeps the full command.

**Session state.**

| Mark | Meaning | How it is known |
|---|---|---|
| `●` | Running, with `busy`, `idle` or `working` when known | Claude Code: `~/.claude/sessions/<pid>.json` names the session and its process is alive. Copilot: the session folder holds `inuse.<pid>.lock` and that process is alive |
| `◐` | Running and waiting for you: Claude Code is `idle` at its prompt | Same marker as `●`, with `status` `idle`. Shown as `waiting for you`; `/waiting` finds it. Codex and Copilot have no such marker |
| `○` | Closed, including sessions ended with `ctrl+c` | The marker above is gone or its process is dead |
| `◌` | Not recorded | Codex keeps no per-session marker on disk. `working` is shown while one of its turns is open |

The detail pane colours code by language: fenced blocks in messages, and the code in tool calls by file extension. It also formats fenced blocks and whole files an agent wrote, with the formatters found on `PATH` (`gofmt`, `rustfmt`, `csharpier`, `prettier`, `black`, `shfmt`, `taplo`, `sqlfmt`; JSON is built in), and lints whole files with `shellcheck`, `eslint`, `ruff`, `yamllint` or `markdownlint`. A missing tool shows one faint hint and the code stays as logged. Nothing is written to your files or logs. Formatters run in the session's folder, so they read its config; `--format=false` turns this off.

When a top-level session starts waiting for you while agent-trail runs (Claude Code goes `idle`, or a Codex or Copilot turn ends), the footer says so, the terminal bell rings and a desktop notification is sent (OSC 9; inside tmux it goes through `allow-passthrough`). Several at once give one alert. Sessions started by a program are skipped while hidden. `--notify=false` keeps the footer notice and turns off the bell and the desktop notification.

**Per session:** state, agent, subagents, model, git branch (the folder's current branch), permission mode, billing, active time, tokens in (with cache reads and writes), tokens out (with reasoning), cost, rate-limit and context use, lines added and removed, number of model calls.

**Prompt cost.** Each prompt row starts with what its turn cost: the priced model calls from that prompt to the next one in the same session, agents included. `$1.23+` means some calls in the turn had no price. Prompts with no priced call show nothing. The session's `Turns` field gives the prompt count and the costliest prompt.

**Claude usage windows.** On a subscription the 5-hour and 7-day windows are the real limit. They show as a `Claude` row in Totals and at the start of a Claude session's `Limits` line, with the reset time and the age of the figures. They come from the usage Claude Code caches in `~/.claude.json`, or from a statusline-fed file such as the one abtop writes (`~/.claude/abtop-rate-limits.json`); whichever is newer is shown. Claude Code refreshes its own cache only occasionally, so the age matters. Nothing is shown when neither exists.

### Issues screen

`i` opens the repository's issues, read-only, through `gh api graphql` (the `project` scope is needed for Projects). The list is grouped by the Status column of the repository's first linked GitHub Project, up to 100 items per project; `P` switches to the next project and finally to the repository's open issues. The detail pane has three tabs, switched with `[` and `]`:

| Tab | Shows |
| --- | --- |
| Overview | State, author, dates, every project field (Status, Priority, Iteration, ...), assignees, labels, milestone, parent, sub-issue progress, and the description as markdown |
| Comments | The first 50 comments |
| Linked | Pull requests that close the issue, and its sub-issues |

`enter` on a closing pull request in the Linked tab jumps to it on the pull requests screen when it is open. `o` opens the issue, or the selected comment, pull request or sub-issue, in the browser. `R` refreshes, `/` filters, `z` zooms, `esc` goes back.

## Cost and billing

| | Billing detected from | Shown |
|---|---|---|
| Claude Code | The `oauth-2025-04-20` beta on recorded API requests: present means a Claude subscription, absent means an API key | Cost per model call. Also the total Claude Code records for the session, labelled `Reported` |
| Codex | `plan_type` in the rate-limit data: a ChatGPT plan, or none for an API key | Cost per model call and rate-limit use |
| Copilot | `isByok` on each model call: bring-your-own-key, or the Copilot plan | Premium requests, and cost per model call |

In the info box, a subscription cost is labelled `~$… API-equivalent`: what the same tokens would cost at the provider's API list price. Billed to an API key, it is shown in red.

**Prices are not built in.** They come from [LiteLLM's public price list](https://github.com/BerriAI/litellm/blob/main/model_prices_and_context_window.json) (Anthropic and OpenAI entries only):

- Downloaded on first run and cached in your user cache folder (`~/Library/Caches/agent-trail` on macOS, `~/.cache/agent-trail` on Linux).
- Refreshed in the background once the cache is a day old. The download is a plain GET of that public file; nothing about your sessions is sent (the one exception is the summary you ask for with `y`, see Summary).
- When a model is missing from the list, or the list lacks the rate for a kind of token the call used (for example cache writes), that call's cost is not shown. It is never guessed.
- Claude Code context use is the last call's prompt size divided by the model's `max_input_tokens` in the list. It is not shown when the list has no limit for the model.
- `--offline` uses the cached copy only. `--prices` prints the price used for each model in your history.

To correct or add a price, create `~/.config/agent-trail/prices.json` in the same format. Its entries replace the list's:

```json
{
  "claude-sonnet-5-5": {
    "input_cost_per_token": 2e-06,
    "output_cost_per_token": 1e-05,
    "cache_read_input_token_cost": 2e-07,
    "cache_creation_input_token_cost": 2.5e-06,
    "cache_creation_input_token_cost_above_1hr": 4e-06
  }
}
```

The example is a real case: on 2026-10-22 the list had $0.10 per million cache-read tokens for Claude Sonnet 5.5, while the totals Claude Code itself records imply $0.20. The `Reported` row makes such differences visible.

## Where the data comes from

| CLI | Transcripts | Session name |
|---|---|---|
| Claude Code | `~/.claude/projects/<repo path>*/*.jsonl` and `*/subagents/*.jsonl` | `custom-title`, `agent-name` or `ai-title` entries |
| Codex | `~/.codex/sessions/**/rollout-*.jsonl` | `~/.codex/session_index.jsonl` |
| Copilot CLI | `~/.copilot/session-state/*/events.jsonl` | `workspace.yaml` |

A session belongs to the repository when the working directory it recorded is the repository or a folder inside it. A session also belongs when its folder is inside any git worktree of the repository, wherever that worktree lives; the worktree list is read from the repository's git files and refreshed when a worktree is added or removed. Sibling folders with the same prefix are excluded. A session's branch is the branch currently checked out in its folder (read from git, falling back to the one the transcript recorded). When the listed sessions sit on more than one branch, each session row shows a faint ` · <branch>` hint.

These formats are not documented by their vendors and can change in any CLI release. A record of a known type whose fields no longer decode is shown as `unparsed` rather than dropped, so format changes are visible.

## Develop

```sh
go test -race ./...
golangci-lint run ./...      # linters and formatter checks, configured in .golangci.yml
golangci-lint fmt ./...      # apply gofumpt and goimports
```

Pushing a `v*` tag builds and publishes release binaries with GoReleaser.

## License

MIT
