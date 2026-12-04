# UX conventions

slurmtui copies k9s and sofka. Each choice names its source. Slurm semantics are in `slurm-domain.md`.

The prototype on branch `prototype/visual-system`, commit `1944627` (`cmd/proto-visual/`, header style H2 "k9s"), is the reference for this design. Run it with `go run ./cmd/proto-visual` and press `F2` once to get H2. Where this file and the prototype do not agree, this file is correct.

## Layout

The start screen is the Overview. It has four bands, from top to bottom: the header (5 rows), the Nodes pane, the Jobs pane and the bottom line (1 row). Example at 100x32:

```
 Context  prod                          j/k   move         /     filter
 Cluster  lamp                          enter jobs         tab   jobs pane
 User     alice                         d     describe     q     quit
 Slurm    26.05.5                       D     drain        ?     more
 Expires  18:00                         U     resume

 ┌ Nodes 40 · ◆ 2 draining · ◆ 2 drained · ✕ 2 down ─────────────────────────── cpu 56% · mem 54% ┐
 │ NAME  STATE ↑     CPU ALLOC  CPU TOTAL  MEM ALLOC  MEM TOTAL  REASON                           │
 │▌n07   ✕ down*             0         64        0.0      256.0  Not responding                   │
 │ n23   ✕ down*             0         64        0.0      256.0  Not responding                   │
 │ n05   ◆ draining         64         64      250.0      256.0  bad DIMM slot 3, ticket INC-204… │
 │ n06   ◆ drained           0         64        0.0      256.0  GPU 2 fell off the bus (Xid 79)… │
 │ n21   ◆ drained           0         64        0.0      256.0  kernel panic after OFED update,… │
 │ n30   ◆ draining     48/64   180/256   1/4  alice  40m   nvlink errors on GPU 1 and 3 (ECC un… │
 └────────────────────────────────────────────────────────────────────────────────────────────────┘

 ┌ Jobs 120 · 69 running · 31 pending ────────────────────────────────────────────────────────────┐
 │ ID    PARTITION  NAME     USER   STATE ↑         TIME  TIME_LEFT  NODES  NODELIST(REASON)      │
 │▌4729  cpu        ml-hpo   heidi  ◷ PENDING      5h49m                 1  (AssocGrpCPULimit)    │
 │ 4854  gpu        eval-s…  erin   ◷ PENDING      5h54m                 2  (ReqNodeNotAvail, Un… │
 │ 4738  cpu        md-run   ci     ◷ PENDING      4h58m                 4  (BeginTime)           │
 │ 4730  cpu        render…  grace  ◷ PENDING      1h50m                 4  (ReqNodeNotAvail, Un… │
 │ 4855  bigmem     genome…  frank  ◷ PENDING      1h55m                 1  (AssocGrpGRESRunMinu… │
 │ 4739  bigmem     nwchem…  judy   ◷ PENDING      5h59m                 3  (JobHeldUser)         │
 │ 4731  bigmem     blast-…  frank  ◷ PENDING      2h51m                 3  (QOSMaxCPUPerUserLim… │
 │ 4856  cpu        report   grace  ◷ PENDING      2h56m                 1  (QOSMaxJobsPerUserLi… │
 │ 4740  gpu        lammps…  ivan   ◷ PENDING         1h                 2  (AssocGrpCPULimit)    │
 │ 4732  gpu        gromac…  erin   ◷ PENDING      3h52m                 2  (Dependency)          │
 │ 4857  cpu        backup…  root   ◷ PENDING      3h57m                 1  (BeginTime)           │
 └────────────────────────────────────────────────────────────────────────────────────────────────┘
                                                                                               ● 3s
```

- Header: the Context information at the left, the key hints of the focused pane in the middle, and the logo at the right (k9s). Header gives the rules.
- Nodes pane: on top. Its height comes from its rows, to a maximum of 2/5 of the body (Height).
- Jobs pane: under the Nodes pane. It takes all other rows of the body.
- Bottom line: only the flash and the freshness, at the right. While the user types a filter or a command, the prompt is at the left (Bottom line).
- At 30 rows or more, one blank row is under the header and one blank row is between the two panes. Below 30 rows, there are no blank rows. The 80x24 screen thus has no blank row.
- `:nodes` and `:jobs` show one pane at full body height, with no Overview split (Navigation). Describe and raw JSON also use the full body. Help is a pop-up (Describe, raw JSON and help).

## Visual system

### Colours

slurmtui uses only the default foreground and background of the terminal, and the 16 ANSI colours (0 to 15). It uses no hex colour and no 256-colour index. Thus the terminal theme of the user sets the real colours. The attributes are bold, faint and reverse. slurmtui never paints a background, except with reverse.

Colour is never the only signal. Each state has a glyph and a word. Focus has the `▌` bar and reverse video. A dialog type has a word in its title.

| Role | Colour | Used for |
|---|---|---|
| `text` | default | cell text, info values, dialog text |
| `dim` | default, faint | unfocused frames, info labels, hint labels, counts in titles, ` · ` separators, ended jobs, the TIME of a pending job, `—` for an empty describe value |
| `key` | default, bold | hint keys, column header row, group names in describe and help |
| `focus` | 4 (blue) | the border of the focused frame, the name in its title (bold), the `▌` of the focused pane (bold), Resume dialog, help, describe, raw JSON, setup form |
| `ok` | 2 (green) | running jobs, allocated and mixed nodes, info flash, the `●` of freshness, JSON strings |
| `warn` | 3 (yellow) | drained and draining nodes (bold), Drain dialog, `[read-only]` (bold), warning flash, `○` of stale freshness, JSON numbers and booleans |
| `bad` | 1 (red) | down nodes (bold), failed jobs, Cancel dialog, error pop-up, error flash, field errors, `User root` (bold) |
| `accent` | 6 (cyan) | completing jobs, filter text in a title, the `/` and `:` prompt, describe keys, JSON keys, the `▸` of the setup form, `↓ more` |
| `cursor` | reverse, bold | the cursor row of the focused pane, the focused button |

`internal/ui/colors.go` holds one constant for each role, as an ANSI index. The `logo*` constants colour the can logo. No other file has a colour value.

### State glyphs

The STATE cell is the glyph, 1 space, then the label. Only the STATE cell has the state colour. The other cells of the row are in `text`, or in `dim` for an ended job (k9s dims completed pods).

| Node class | Glyph | Colour | Rule (`state[]`) |
|---|---|---|---|
| down | `✕` | `bad` bold | base DOWN, or flag FAIL or NOT_RESPONDING |
| drain | `◆` | `warn` bold | flag DRAIN, and not down |
| mixed | `◐` | `ok` | base MIXED |
| allocated | `●` | `ok` | base ALLOCATED, or base COMPLETING |
| idle | `○` | `text` | base IDLE, and no flag of the other row |
| other | `◌` | `dim` | all other states: POWERED_DOWN, POWERING_UP, MAINTENANCE, REBOOT_*, RESERVED, UNKNOWN and more |

The first matching row wins. Thus `drain*` on a DOWN node is down, not drain.

| Job class | Glyph | Colour | Rule (`job_state[]`) |
|---|---|---|---|
| pending | `◷` | `text` | base PENDING, no COMPLETING or STAGE_OUT flag |
| running | `▶` | `ok` | base RUNNING or SUSPENDED, no COMPLETING or STAGE_OUT flag |
| completing | `◼` | `accent` | flag COMPLETING or STAGE_OUT |
| completed | `✓` | `dim` | base COMPLETED |
| failed | `✕` | `bad` bold | base FAILED, NODE_FAIL, BOOT_FAIL or OUT_OF_MEMORY |
| stopped | `✕` | `bad` | base CANCELLED, TIMEOUT, PREEMPTED or DEADLINE |

A job is ended when its class is completed, failed or stopped.

### Grid

- Frames start in screen column 1 (0-based) and end 1 column before the right edge of the screen. Thus each frame is the terminal width minus 2. This is the outline.
- Text outside the frames starts 1 column inside the outline: the header, the bottom line and the size message start in column 2. Text at the right ends 1 column left of the right border. A box line sits in the middle of its cell, so this keeps text visibly inside the frame.
- Text in a frame starts in column 3: the column header row and the cells. This is the left edge of the grid.
- In a table row, column 2 is the lead cell: `▌`, `▸` or a space. The first cell starts in column 3.

### Frames

- All frames use the square border `┌ ┐ └ ┘ ─ │`.
- The title starts after the top-left corner, with 1 space on each side: `┌ Nodes 40 ─…┐`.
- A frame can have a text at the right of the top border: `─ cpu 56% · mem 54% ┐`. If the title and the right text do not fit with 3 border cells between them, the right text is not shown.
- A title that is wider than the frame is cut with `…`. The top border always ends with `┐`.
- One frame has the focus at a time. Its border is in `focus`, and the name in its title is in `focus` bold. The other frames have a `dim` border and a `dim` bold name.

### Frame titles

The title is the name, then facts separated by ` · ` in `dim` (k9s `[count]`, in words).

- Nodes: `Nodes 40 · ◆ 2 draining · ◆ 2 drained · ✕ 2 down`. The number after the name is the count of rows in the pane, in `dim`. The problem counts are for all nodes, in the node class colour, bold. A count of 0 is not shown. Draining and drained use the sinfo label (`slurm-domain.md` §1).
- Nodes right text: `cpu 56% · mem 54%` in `dim`. This is allocation over usable nodes (`slurm-domain.md` §5).
- Jobs: `Jobs 120 · on n02 · 69 running · 31 pending`. The number is the count of rows in the pane. `on n02` is in `text` and shows only when the pane has a node scope. `running` counts the running, suspended and completing rows of the pane: the group that sorts with the running jobs (Jobs view). `pending` counts the pending rows. A count of 0 is not shown.
- A filter adds ` · /<text>` in `accent` at the end of the title.
- Describe: `Describe · n02`, `JSON · 4851`. Help: `Help`.

### Height

- Body: the terminal height minus the header (5 rows), minus the bottom line (1 row), minus the blank row under the header (Layout). The body is at least 7 rows.
- Nodes pane height: `min(N + 3, max(floor(body × 2 / 5), 5))`. N is the count of rows in the Nodes pane, and at least 1. The 3 rows are the two borders and the column header row.
- Jobs pane height: all other rows of the body, minus the blank row between the panes (Layout). At 160x50 with 40 nodes, the body is 43 rows, the Nodes pane is 17 rows and the Jobs pane is 25 rows.
- The heights do not change when the focus moves, when the cursor moves, or when the Jobs pane gets or loses a scope. A pane with fewer rows than its height has blank rows at the bottom.
- When the rows do not fit, the pane shows a window that keeps the cursor row visible (sofka). The column header row is always the first row in the frame.

### Table rows

- Lead cell: `▌` in `focus` bold on the cursor row of the focused pane. `▌` in `dim` on the cursor row of a pane without focus. `▸` in `dim` on the node that scopes the Jobs pane. A space on other rows.
- The cursor row of the focused pane is in reverse and bold, across the full inner width. All its cells, the STATE cell too, take the reversed default colours. The state colour does not show on this row. The glyph and the word still show the state.
- The cursor row of a pane without focus has no reverse.
- Columns are separated by equal gaps of 3 spaces or more (Column widths). The last column ends 1 cell before the right border.
- No row is wider than its frame.
- The column header row is in `key`. The sort arrow ` ↑` (default direction) or ` ↓` (reversed) follows the name of the sorted column, in the same style. With the default order of the pane, the arrow is on STATE.
- An empty pane shows one row in `dim` under the column header row: `no nodes`, `no jobs`, `no jobs on n02`, `no nodes match /x`, `no jobs on n02 match /x`. A row that is too long is cut with `…` and keeps the 1-cell right margin.
- Age format (AGE, TIME, TIME_LEFT, the times in describe and in dialogs), as k9s with hours from 1 hour: under 2 minutes `90s`; under 10 minutes `3m20s`; under 1 hour `40m`; under 8 hours `2h2m` (`1h` when the minutes are 0); under 2 days `6h`; under 8 days `3d4h`; under 2 years `40d`; under 8 years `2y30d`; then `9y`.

### Column widths

The table divides its inner width between the columns (sofka `distribute_column_widths`). The budget is the frame width minus 2 (border), minus 1 (lead cell), minus 1 (right margin), minus the gaps between columns.

The gap is 3 spaces when a column must be cut or dropped. When every column fits at its full width with 3-space gaps, the spare width makes all gaps wider by the same amount, so the table fills the frame (k9s). What is left after that goes to the Flex columns. Each pane computes its own gap.

Each column has a kind:

- Fit: the width of its widest cell in all rows of the pane, or of its header when that is wider, but not more than its cap. A cell that is longer than the cap is cut. The width comes from the values that the pane has now, not from the longest value that slurmtui can show. Thus STATE is narrow when all states are short, and it gets wider when a longer state comes.
- Flex: shares the remaining budget by weight.

| View | Fit (cap) | Flex (weight) |
|---|---|---|
| Nodes | NAME (20), STATE, CPU ALLOC, CPU TOTAL, MEM ALLOC, MEM TOTAL, GRES ALLOC, GRES TOTAL, BY (12), AGE | REASON (1) |
| Jobs | ID, PARTITION (10), USER (12), STATE, TIME, TIME_LEFT, NODES | NAME (1), NODELIST(REASON) (3) |

- A Fit width uses all rows of the pane, also the rows out of its window. Thus the widths do not change when the window scrolls.
- The CPU, MEM and GRES columns, TIME, TIME_LEFT and NODES are right-aligned. All other columns are left-aligned.

The budget that remains after the Fit columns goes to the Flex columns (sofka waterfall):

1. If the share by weight of a Flex column holds its widest cell, the column gets that width. The other Flex columns share the remainder. This step repeats until no other column gets its full width.
2. If all Flex columns got their full width, the surplus goes to them by weight. Thus the table always fills the frame width, and the columns do not pack to the left.
3. If some Flex columns did not get their full width, they share the remainder by weight. The last Flex column also gets the cells that the division by weight leaves. Thus the table fills the frame. No Flex column is narrower than its header.

- A cell that is wider than its column is cut and ends with `…` (U+2026). No space goes before the `…`: `required…`, not `required …`.
- ID is never cut (squeue form, see Jobs view).
- If the budget cannot hold each Fit column at its width and each Flex column at its header width, slurmtui removes columns in the order that States gives.

### Header

```
 Context  prod  [read-only]    j/k   move           /     filter       <logo>
 Cluster  lamp                 enter jobs           tab   jobs pane
 User     alice                d     describe       q     quit
 Slurm    26.05.5              D     edit reason    ?     more
 Expires  18:00                U     resume
```

- The header has no frame. It is 5 rows high.
- Info rows: `Context`, `Cluster` (`meta.slurm.cluster`), `User`, `Slurm` (version), `Expires`. The label is in `dim`, padded to 9 cells. The value is in `text`. The Context value is bold. `User root` has the value in `bad` bold.
- `Expires` shows only with a Provided token: the token `exp` in local time, `HH:MM`. With a Signed token, the row is blank.
- In read-only mode, `[read-only]` in `warn` bold follows the Context value, after 2 spaces (sofka).
- Key hints: a grid that starts 4 cells after the widest info row. The info rows include `[read-only]` and `Expires` when they show in this session. These do not change in a session, so the grid does not move when the focus or the row changes. The `Cluster` and `Slurm` values come with the first reply, so the grid can move one time then, when one of them is wider than the other rows. The grid fills column by column (k9s). It has at most one row for each info row (4 rows when `Expires` is not shown), and the columns are balanced: with 6 hints and 5 rows, each column has 3 hints. `? more` is the last hint. Grid columns are 4 spaces apart.
- Each hint is the key in `key`, padded to the widest key of the grid, 1 space, then the label in `dim`, padded to the widest label of the grid. Thus all grid columns have the same width.
- The logo is the pixel soda can (`canLogo` in `internal/ui/logo.go`): 5 rows, 7 cells, in half blocks (`▀ ▄ █`), on rows 1 to 5. It has a solid body, one label band and a tab in the centre of the lid. Each cell has 1 `logo*` colour and no background. The lid, the right edge and the bottom are in `BrightBlack`, so the can also shows on a light background. The right edge of the logo is in the column of the right edge of the frames. The pictures are in `assets/`.
- The grid ends at or before the right edge of the frames. If the grid does not fit, slurmtui hides the grid and the logo. If the logo does not fit with 4 cells after the grid, slurmtui hides only the logo. The info rows always show.

### Key hints

The hints show the keys of the focused pane, in this order. They change with the row under the cursor (contextual hints).

- Nodes pane: `j/k move`, `enter jobs`, `d describe`, then `D edit reason` and `U resume` when the node has the DRAIN flag, `D drain` and `U resume` when the node is down without DRAIN, or `D drain` for all other nodes. Then `/ filter`, or `esc clear filter` while the pane has a filter. Then `tab jobs pane`, `q quit`, `? more`.
- Jobs pane: `j/k move`, `d describe`, `ctrl-d cancel`, then `esc clear filter` while the pane has a filter, `esc all jobs` while it has a node scope, or `/ filter`. Then `tab nodes pane`, `q quit`, `? more`.
- Full-screen `:nodes` and `:jobs`: the same hints, without the `tab` hint.
- Describe and raw JSON: `j/k scroll`, `esc back`, `? more`. Help: `j/k scroll`, `esc back`.
- Dialog: `tab next button`, `enter confirm`, `esc keep`. Drain dialog: `type reason` first.
- Error pop-up: `enter ok`, `esc close`. When its text scrolls, `j/k scroll` first.
- Sort picker: `j/k move`, `enter sort`, `esc close`.
- Read-only: no `D`, `U` or `ctrl-d` hint.
- `y`, `S`, `g/G`, the page keys, `:` commands and `ctrl-r` are only in help.
- The keys in the hints and in help come from the keymap (Keymaps). This section shows the `default` keys.

### Bottom line

- The bottom line is the last screen row. It has no frame.
- At other times than typing, it holds only the flash and the freshness, at the right: the flash, 2 spaces, the freshness, 1 space. Thus the freshness ends in the column of the right border.
- Freshness: `● 3s` while the last refresh worked (`●` in `ok`, the age in `dim`). `○ stale 47s` after a failed refresh (`○` in `warn`, the text in `dim`). `○ no data` in `dim` before the first load completes (sofka `sync_indicator`).
- Flash: info in `ok`, warning in `warn`, error in `bad`. A warning is a key that does nothing in the current place. An error is a failed refresh. If the flash does not fit, it is cut with `…`.
- While the user types a filter: `/` in `accent` bold at column 1 (the border column), so the typed text starts in column 2, the text in `text`, a `█` cursor in `accent`, 2 spaces, then `enter keep · esc undo · filtering Nodes` in `dim`. A command uses `:` in the same form, with `enter run · esc cancel`.
- Text fields: the filter, the `:` prompt, the dialog field and the setup form fields take the same keys (k9s). Type or paste to add text, `backspace` removes one character, `ctrl-u` clears the field. A paste puts a space for each line break, because a field holds one line. While a dialog field has the focus, these keys go to the field before the dialog keys.
- While a dialog is open, the header is faded (Dialogs). Thus the bottom line shows the dialog hints at column 2, in the hint form, separated by ` · `. If they do not fit, slurmtui removes hints from the end, but keeps `enter confirm` and `esc keep`.

### Dialogs

```
 ┌ Drain n02 on prod (lamp) ────────────────────────────────────┐
 │                                                              │
 │  No new jobs start on n02. Running jobs finish.              │
 │                                                              │
 │  7 jobs run here                                             │
 │    4850     it-k3x9q2        ci     1d0h left                │
 │    4830+1   het-workers      carol  23h48m left              │
 │    4820_3   sweep            dave   23h53m left              │
 │    4798     cfd-solve        bob    18h43m left              │
 │    and 3 more                                                │
 │  Empty by ~Fri 12:00 (latest time limit)                     │
 │                                                              │
 │  ▸ Reason  █                                                 │
 │                                                              │
 │                       Drain      Keep                        │
 │                                                              │
 └──────────────────────────────────────────────────────────────┘
```

- A dialog is a pop-up: a frame in the centre of the body. Its width is half the screen width minus 2, but at least 64 cells, and never wider than the screen minus 2. Its height fits its content, but never more than the body height minus 2.
- Pop-up fade: under each pop-up (dialog, error pop-up, help, sort picker, setup form), all rows above the bottom line are drawn again in `dim`, with their colours removed. Text and pane borders keep their shape. The bottom line keeps its colours.
- Pop-up margin: a blank margin of 1 cell goes around the frame on all 4 sides. Thus no faded character touches the border. The frame and its margin stay in the body. They never cover the header or the bottom line.
- The title is bold, in the border colour. It names the action, the target, the Context and the cluster: ` Drain n02 on prod (lamp) `. When Slurm sends no cluster name, the title has only the Context: ` Drain n02 on prod `. The colour shows the type: Drain and Edit reason in `warn`, Resume in `focus`, Cancel in `bad`.
- Body rows start 2 cells inside the border. A blank row is above the first body row.
- Drain body: `No new jobs start on n02. Running jobs finish.`, then the jobs on the node:
  - `N jobs run here` in `key`, then one row for each running or completing job whose hostlist holds the node: ID, name, user and time left (`slurm-domain.md` §3, TIME_LEFT). The ID column is 8 cells, the name column 16 cells (cut with `…`), the user column 6 cells. Rows are newest ID first. A job with no limit of its own uses its partition's limit. A job with no limit at all shows `no time limit`. One job shows `1 job runs here`.
  - After 4 jobs, `and N more` in `dim`. When the dialog does not fit in the body, it lists fewer jobs. Thus the field, the buttons and the error row always show.
  - `Empty by ~Fri 12:00 (latest time limit)` in `dim`: the clock time plus the largest time left, as `Mon 15:04`. If one of the jobs has no time limit, the row is `Empty by: unknown (a job has no time limit)`.
  - With no job: `No jobs run on n02.` in `dim`.
- Edit reason body (`D` on a node with the DRAIN flag): `The node stays drained. Only the reason changes.`, the jobs on the node, then the Reason field with the current reason. Title ` Edit reason of n05 on prod (lamp) `. Buttons `Save` / `Keep`.
- Resume body: `n02 takes new jobs again. Its reason is cleared.`, then `Reason: <reason>` and `Set by alice, 2h3m ago` in `dim`. The age uses the AGE format. A blank BY shows `an unknown user`. With no reason: `No reason is set.` in `dim`.
- Cancel body: `Slurm stops job 4851. Its work is lost.` For an array record or a het job, the row that follows names the scope: `This stops all tasks of array 1234.` or `This stops all components of het job 1234.`
- Input field: `▸ ` in `warn`, the label, 2 spaces, the value in `text`, and a `█` cursor in `warn`. Without the focus, `▸` and `█` do not show. The Drain field starts empty. A paste goes into the focused field, with each line break as a space. `ctrl-u` clears the field (Bottom line, Text fields).
- Buttons are on one row, in the centre, 4 spaces apart. A button is its label with 1 space on each side, and no brackets. The focused button is in `cursor`. Other buttons are in `dim` (k9s dialog).
- An error from the dialog (for example `Reason is required`) is on a row under the buttons, in `bad`.
- `esc` does the same as the `Keep` button (k9s).

### Error pop-up

- An error pop-up uses the dialog rules (width, fade, margin). Its border and title are in `bad`.
- Refused action: title `Error`. The body is the action and target in bold (`Drain n05`, `Edit reason of n05`, `Resume n05`, `Cancel job 1234`), a blank row, then Slurm's full message. Long text wraps. It is never cut. Then one button, `OK`.
- The pop-up is never taller than the body minus 2. When the text does not fit, the text scrolls with `j/k` and `g/G`, as in help. The title, the action and target, and the `OK` button stay. When more text is below, the last text row is `↓ more` in `accent`. When more text is above, the first text row is `↑ more` in `accent`.
- Failed refresh: title `Refresh failed`. The body is the Context URL in bold, then the error. It opens when a refresh fails with a new error. The next failures with the same error do not open it again. A different error opens it again.
- `enter` or `esc` closes it. Other keys do nothing.
- It opens on top of an open dialog, help or prompt. Until it closes, it gets all keys and pastes. Then the dialog, help or prompt under it gets them again.
- The bottom line shows its hints (Key hints) and the freshness.
- Refresh continues under an error pop-up.

### Forms

```
 ┌ Connect to Slurm ────────────────────────────────────────────┐
 │                                                              │
 │  ▸ Context name  prod█                                       │
 │    URL           https://slurm.example:6820                  │
 │    CA file                                                   │
 │    User          alice                                       │
 │    Token source  ‹ Key file ›                                │
 │    Key file      ~/.config/slurmtui/keys/prod.key            │
 │                                                              │
 │                   Test and save      Quit                    │
 │                                                              │
 │  Key file: no such file                                      │
 │                                                              │
 └──────────────────────────────────────────────────────────────┘
```

The setup form uses the dialog rules, plus these rules (sofka `draw_plugin_form`):

- The frame is 64 cells wide and in `focus`, with the title in `focus` bold. Only the form and the bottom line show. There is no header and no pane.
- Rows start 2 cells inside the border, as in a dialog.
- The top row of the form does not move. It is where the form without a note or an error is in the centre. A note or an error makes the form grow down.
- The focused field has `▸ ` in `accent`, the label in `text`, and the value with a `█` cursor in `accent`. Other fields have the label in `dim` and the value in `text`.
- Labels are padded to the longest label plus 2 spaces, so all values start in one column.
- A choice field shows `‹ value ›`, with `‹` and `›` in `dim`. `←` and `→` change the value.
- A check error or a test error is on a row under the buttons, in `bad`. It starts with the field name (Setup form).
- The bottom line shows the hints of the form: `tab next · shift-tab previous · ←/→ change · enter select`.

### Describe, raw JSON and help

- Describe and raw JSON use the full body in one frame with a `focus` border. The header and the bottom line stay. Titles: `Describe · n02`, `JSON · n02`, with `Describe` or `JSON` in `focus` bold, ` · ` in `dim` and the name in `text`.
- Describe: one row for each field. The key is in `accent`, padded to 16 cells. The value is in `text`. An empty value is `—` in `dim`. The state value has its glyph and its class colour.
- A group name (`CPU`, `Memory`, `Times`, `Files`) is in `key`, with a blank row above it.
- Raw JSON: keys in `accent`, strings in `ok`, numbers, `true` and `false` in `warn`, `null`, brackets, colons and commas in `dim`. Indent is 2 spaces.
- Help is a pop-up in the centre of the body, with the dialog fade and margin (Dialogs). Its frame is in `focus` with the title `Help`. It is as wide as its content plus 2 cells at the right, but never wider than the screen minus 2. It has one group for each place: `Nodes pane`, `Jobs pane`, `Both panes`, `Dialogs`, `Describe, JSON`, `Commands`. The group name is in `key`, 2 cells inside the border. Each key row is indented 2 more cells: the key in `key`, padded to the widest key of all groups plus 2, then the action in `text`. Thus all groups have the same key column. The groups go into 3 columns, 2 columns or 1 column: as many as the width holds. There is no blank row above the first group, and one blank row above the bottom border. `esc`, `q` or `?` goes back to the same view and cursor. Help opens at its first row. `ctrl-r` refreshes under it. The bottom line shows `j/k scroll · esc back`.
- After the key groups, help shows two legend groups, with the same layout as the key groups. Each row has one entry: the glyph in the key column, in its state colour (suffixes in `key`), then the word in `text`:
  - `States`: `✕` down or failed, `◆` drain, `◐` mixed, `●` allocated, `○` idle, `◌` other, `◷` pending, `▶` running, `◼` completing, `✓` completed.
  - `Node suffixes`: `*` not responding, `~` powered off, `#` powering up, `!` power down pending, `%` powering down, `$` maintenance, `@` reboot requested, `^` reboot issued.
- These views do not wrap. A line that is too long is cut with `…`. `j` and `k` scroll. `pgdown` or `ctrl-f` scrolls one page down, `pgup` or `ctrl-b` one page up. A page is the rows that the view shows. Help is never taller than the body minus 2. When help does not fit, it scrolls with `j/k`, `g/G` and the page keys. In help, a page is 2 rows less than the rows that show, so that the row under `↓ more` shows after a page down. When help has more rows below, its last visible row above the blank row is `↓ more` in `accent`. When it has more rows above, its first row is `↑ more` in `accent`.

### Sort picker

```
 ┌ Sort Nodes by ───────────────┐
 │                              │
 │ ▌default ↑                   │
 │  NAME                        │
 │  STATE                       │
 │  CPU ALLOC                   │
 │  ...                         │
 │  REASON                      │
 │                              │
 └──────────────────────────────┘
```

- `shift-s` opens the sort picker of the focused pane (sofka). It is a pop-up in the centre of the body, with the dialog fade and margin (Dialogs). Its frame is in `focus`, with the title `Sort Nodes by` or `Sort Jobs by` in `focus` bold.
- It is as wide as its longest entry or title plus 5 cells, but at least 32 cells and never wider than the screen minus 2. It is as high as its entries plus a blank row above and below them. When the entries do not fit, a window keeps the cursor row visible.
- Entries: `default` first (the default order of the pane), then each column of the pane in screen order. Columns that a narrow screen drops are in the list too.
- The active entry has the sort arrow ` ↑` or ` ↓`, as in the column header.
- Entry rows start 2 cells inside the border. The cursor row has `▌` in `focus` bold in the first cell, and the entry in `cursor` across the inner width minus 1 cell.
- The cursor starts on the active entry. `j/k`, the arrows and `g/G` move it. `enter` sorts (Sorting) and closes the picker. `esc` or `q` closes it with no change. Other keys do nothing.
- Refresh continues under the picker.

## States

- No complete Context (no config file, or flags and env that leave a value out): the setup form opens (see Setup form).
- First load fails: empty panes, the `Refresh failed` pop-up and the error in the flash, retrying each tick.
- A config file that exists but is incorrect (bad YAML, unknown field, unsafe key file, `http` to a host that is not loopback) stops slurmtui before the UI opens, with a non-zero exit code and a message that names the field.
- Empty pane: `Nodes 0` and the row `no nodes`. Filter with no match: `Nodes 0 · /x` and the row `no nodes match /x`.
- Expired Provided token: refresh stops and the flash holds `SLURM_JWT expired at <time>; get a new token and restart`.
- Data from Slurm that slurmtui cannot parse (bad hostlist, bad GRES string, unknown shape) is an error in the flash naming the field and value, never a guess. A field of the wrong JSON type gives `node "n1": cpus: "sixty-four" is not int`.
- Terminal smaller than 80x24: the screen shows only `terminal too small (80x24 minimum)` in `bad`, on the top row from column 2 (Grid). No frame.
- Narrow terminals: first the logo goes, then the hint grid (Header). Then each pane removes columns in its order, until the budget of Column widths holds:
  - Nodes: BY, AGE, then GRES ALLOC and GRES TOTAL together, then MEM ALLOC and MEM TOTAL together. Then REASON is cut. An allocated value never shows without its total.
  - Jobs: TIME_LEFT, PARTITION, NODES, USER, TIME. Then NAME and NODELIST(REASON) are cut.
- The right text of the Nodes title (`cpu 56% · mem 54%`) goes when it does not fit (Frames).

## Nodes view

The Nodes pane of the Overview and the full-screen `:nodes` view use the same columns: NAME, STATE, CPU ALLOC, CPU TOTAL, MEM ALLOC, MEM TOTAL, GRES ALLOC, GRES TOTAL, BY, AGE, REASON.

- Default sort: by severity, then natural by name (`n2` before `n10`). The severity order is the node class order of State glyphs: down, drain, mixed, allocated, idle, other.
- STATE: the glyph, then the sinfo long label, lowercase, with one suffix character (`draining`, `drained`, `idle*`, `idle~`). Rules in `slurm-domain.md` §1.
- CPU ALLOC and CPU TOTAL: `alloc_cpus` and `cpus`. MEM ALLOC and MEM TOTAL: `alloc_memory` and `real_memory` in GiB (MiB/1024), always with one decimal. This is allocation, not load. Each number has its own column, as in the k9s Nodes view (CPU, CPU/A, MEM, MEM/A), so the numbers line up.
- GRES ALLOC and GRES TOTAL: GPUs in use and GPUs configured, for example `1` and `4`. Both blank on a node with no GPU. Rule in `slurm-domain.md` §5.
- BY (`reason_set_by_user`), AGE (`reason_changed_at`, k9s age format `2d3h`), REASON. A reason with a blank BY means slurmrestd could not resolve the user.
- Partitions are not a column. They are in describe.

## Jobs view

The Jobs pane of the Overview and the full-screen `:jobs` view use the same columns: ID, PARTITION, NAME, USER, STATE, TIME, TIME_LEFT, NODES, NODELIST(REASON). These are the squeue default columns plus TIME_LEFT.

- Shows every job `/jobs` returns, ended ones included (k9s shows completed pods). Ended rows are in `dim`, except the STATE cell. Ended jobs drop out after MinJobAge.
- Default sort: pending jobs first, by `priority` from high to low. Then running and completing jobs. Then ended jobs. In each group with equal priority, the newest ID is first (ID descending in natural order). A completing or suspended job sorts with the running jobs.
- ID: squeue form: `1234_[3-100]`, `1234_5`, `1234+0`, `1234`. No merging, no truncation.
- STATE: the glyph, then the squeue rule, flag over base, long name in capitals as Slurm sends it (`RUNNING`, `COMPLETING`).
- TIME: for a running job, elapsed since `start_time`, in k9s age format. For an ended job, `end_time` minus `start_time`, so its TIME does not grow. For a pending job, the wait since `submit_time`, in `dim`.
- TIME_LEFT: the time limit minus TIME for a running, suspended or completing job. `UNLIMITED` when the job has no limit. Blank for pending and ended jobs, and when the partition limit applies. Rule in `slurm-domain.md` §3.
- NODES: `node_count`.
- NODELIST(REASON): squeue rule (`slurm-domain.md` §4): `(reason)` for pending and failed-type jobs, the hostlist otherwise. `state_description` replaces the reason when it is set. A reason of `None` shows a blank cell.
- An unknown `job_state` value is an error in the flash that names the job and the value.

## Describe (`d`)

- Node fields, in groups: Name, State (full `state[]` joined with `+`), Reason, Reason by, Reason at, Partitions. `CPU`: Allocated, Total, Specialized, Load (`cpu_load`/100). `Memory`: Allocated MiB, Total MiB, Free MiB. Then Features, Gres (the `gres` string), Reboot pending (`true` when `state[]` holds REBOOT_REQUESTED). `Times`: Boot time, Last busy.
- Job fields, in groups: ID, Name, User, Account, QOS, State (with `state_description`), Reason, Priority, Dependency, Partition, Nodes, Node count, Requested TRES (`tres_req_str`). `Times`: Submit, Waiting (pending only), Expected start (`start_time` of a pending job), Start, End, Elapsed, Time limit, Time left. `Files`: Exit code, Work dir, StdOut, Command.
- Absolute times in local time with the offset.
- Time limit uses scontrol's form: `D-HH:MM:SS`, `UNLIMITED`, or `Partition_Limit` when the job has no limit of its own. Exit code is `return code:signal`, as in scontrol.
- `y` shows the raw JSON object of the node or job, indented.
- Describe and raw JSON read the row again at each refresh. If the row is gone, they say so.
- `j`/`k`, arrows, `g`/`G` scroll. `esc` goes back to the Overview or the full-screen view, with the focus and the cursor on the same row.

## Navigation

- slurmtui starts on the Overview.
- `tab` (and `shift-tab`) moves the focus between the Nodes pane and the Jobs pane. The Nodes pane has the focus at start. Each pane keeps its own cursor, filter and sort.
- `enter` on a node scopes the Jobs pane to that node, and moves the focus to the Jobs pane with the cursor on the first row. The scope holds each job whose `nodes` hostlist contains the node, ended jobs included (k9s node → pods). The flash says `Jobs shows n02 only · esc shows all jobs`.
- `enter` on a job: describe.
- In a scoped pane, a job hostlist that does not expand is an error in the flash that names the job and the value, for example `job 9: nodes "n[1-": ...`.
- `esc` in a pane: first it clears the filter of the focused pane. If there is no filter, `esc` in the Jobs pane removes the node scope. If there is nothing to clear, the flash shows a warning.
- `:nodes` (`:no`) and `:jobs` (`:j`) show one full-screen pane. `:overview` (`:ov`) goes back to the Overview. `:q` and `ctrl-c` quit.
- `q` (k9s): in the Overview, `:nodes` and `:jobs` it quits. In describe and raw JSON it goes back. In help it closes help, and in the sort picker it closes the picker. While the filter, the `:` prompt, a dialog field or the setup form has the focus, `q` is a letter that you type.
- In the full-screen `:nodes` view, `enter` on a node opens the full-screen jobs view scoped to that node. In the Jobs pane and in the full-screen `:jobs` view, `o` on a job opens the full-screen nodes view filtered to its hostlist (sofka, spec story 41), with the title `Nodes 2 · of 1234`. `esc` with nothing to clear goes back one step. At the first full-screen view, it goes back to the Overview.
- `d` describe, `y` raw JSON of the response object (Slurm's stand-in for YAML).
- `/` filters the focused pane by regex. `! x` inverts (k9s). The regex matches the row's cells joined by spaces, without regard to case (k9s). The rows change as you type. `enter` keeps the filter. `esc` while typing puts back the filter from before. A bad regex shows no rows and the error in the flash.
- A key that does nothing in the focused pane is a warning in the flash that names the right place, for example `ctrl-d cancels a job · press tab to focus Jobs`, or `x does nothing here · ? lists the keys`. An unknown command is a warning too: `:xyz is not a command · ? lists the commands`.
- `ctrl-r` refreshes now (k9s, sofka).
- `?` help. `esc`, `?` or `q` closes it.
- To add an action, change three places. In `internal/keymap`, add the action to the catalogue with its places, and give it keys in each preset, with the key text of its Help row and hint. In `bindings` in `internal/ui/keymap.go`, add a row for each pane or layer where it works: the action, its help row, its hint and its `do`. So the keys, the hints and Help of an action come from the keymap and `bindings`. `bindings` also holds the `:` commands and two groups of fixed keys that are in no preset: `ctrl-c`, and the Token source keys of the setup form. The other keys of the setup form (`tab`, `down`, `shift-tab`, `up`, `enter`) are in `Setup.key` in `internal/ui/setup.go`. Read-only mode hides the hints and help rows with `writes`.
- `j`/`k`, arrows, `g` (top), `G` (bottom). `pgdown` or `ctrl-f` moves the cursor one page down, `pgup` or `ctrl-b` one page up. A page is the table rows that the focused pane shows.
- The cursor stays on the same node name or job ID across refreshes. If that row is gone, the cursor keeps its index, clamped (sofka).

## Sorting

- `shift-s` opens the sort picker of the focused pane (Sort picker). Each pane keeps its own sort.
- `enter` on an entry that is not active sorts by it, in the default direction (` ↑`). `enter` on the active entry reverses it (` ↓`), and again goes back to ` ↑`.
- `default` is the default order of the pane (Nodes view, Jobs view). Reversed, the full order turns.
- A column sorts by the value from Slurm, not by the text on the screen:
  - CPU ALLOC, CPU TOTAL, GRES ALLOC, GRES TOTAL, NODES: as numbers, so `10` comes after `8`.
  - MEM ALLOC, MEM TOTAL: by MiB, as numbers.
  - TIME, TIME_LEFT, AGE: by duration. `UNLIMITED` comes after each finite time left.
  - ID: by job ID, then by array task or het job component, as numbers (`5_2` before `5_10`). An array record of tasks that did not start (`5_[3-9]`) comes after the tasks of its array.
  - NAME: natural order (`n2` before `n10`).
  - STATE: by the severity of Nodes view, or the job groups of Jobs view.
  - Other columns: as text, without regard to case.
- A blank cell is last in both directions.
- Reverse turns only the column order. Rows with equal values keep the default order of the pane.

## Actions

| key | pane | action | dialog |
|---|---|---|---|
| `D` | nodes | drain | `Drain n02 on prod (lamp)`, Reason field focused and required, buttons `Drain` / `Keep` |
| `D` | nodes, node with DRAIN | edit reason | `Edit reason of n05 on prod (lamp)`, Reason field focused, prefilled with the current reason, buttons `Save` / `Keep` |
| `U` | nodes | resume | `Resume n02 on prod (lamp)` with the current reason, its user and age, buttons `Resume` / `Keep`, focus on `Keep` |
| `ctrl-d` | jobs | cancel | `Cancel job 1234 on prod (lamp)`, buttons `Cancel job` / `Keep`, focus on `Keep` |

- Node keys follow sofka (`D`/`U`). k9s uses `r`/`u`. Cancel uses delete's key, since cancel is the job's delete.
- Edit reason sends the same request as Drain. Slurm only updates the reason on a drained node (`slurm-domain.md` §2).
- The dialog fixes its target when it opens. Refresh pauses while a dialog is open (k9s). It does not pause under an error pop-up.
- In a dialog: `tab` / `shift-tab` move the focus, `left` / `right` move between buttons, `enter` pushes the focused button (`enter` in the Reason field pushes the action), `esc` is `Keep`. Edit reason opens with the focus in the Reason field, so an accidental `enter` there must cause no change (spec story 63): `enter` while the reason is unchanged sends nothing, closes the dialog and flashes `reason unchanged`.
- An empty Reason is refused in the dialog with `Reason is required`. Slurm itself accepts DRAIN without a reason (`slurm-domain.md` §2), so this copies scontrol.
- An accepted action flashes `drain of n02 accepted`, `reason of n05 updated`, `resume of n02 accepted` or `cancel of job 1234 accepted`, in `ok`. `Keep` flashes `kept n02 as it was`. Action flashes clear after 6 s of clock time. A refresh error stays until a refresh works.
- Help (`?`) lists the action keys.
- Cancel target: `A_T` when `array_task_id` is set; `job_id` with "all tasks of array 1234" in the dialog when `array_task_string` is set; `het_job_id` with "all components of het job 1234" for any het component; `job_id` otherwise. The dialog title names the target that slurmtui sends, for example `Cancel job 1300 on prod (lamp)` for the het component `1300+1`.
- Slurm decides validity. slurmtui does not pre-check permissions or state. `U` on an idle node and `ctrl-d` on an ended job open the dialog, and a refusal opens the error pop-up with Slurm's reply. A rejected action (HTTP error, non-empty `errors[]`) opens the error pop-up. A cancel fails when `status[].error.code` is non-zero.
- After an action, refresh at once.

## Refresh

- One refresh in flight at a time. A tick that fires during a refresh is dropped.
- Nodes, jobs and partitions are fetched together each tick into one `slurm.Snapshot`, which holds the rules that join them (hostlists, time limits). No `update_time`. Partitions give the time limit of a job with no limit of its own (`slurm-domain.md` §3).

## Read-only

- `--readonly`, `--write`, per-context `readOnly`, global `readOnly`. Precedence: flag, then context, then global (k9s). The default is off. `--readonly` and `--write` together are a startup error.
- A Context from the flags or the setup form has no `readOnly` of its own, so the flag or the global setting applies.
- `D`, `U`, `ctrl-d` are unbound and hidden in the hints and in Help. Pressing one in either Overview pane opens no dialog and flashes `read-only mode — action disabled` (sofka). It never suggests `tab` to the other pane.
- As a second guard, the client refuses node updates and job cancels in read-only mode. slurmtui sends only GET requests.

## Setup form

The form opens when slurmtui cannot make a complete Context from the flags and env (ADR 0004). Values from flags and env are filled in. A Context that is in the config file never opens the form: a missing value there (for example its `tokenEnv` is not set) is a startup error that names the value, because the form cannot save a Context with a name that exists.

The form follows the Dialogs and Forms rules in Visual system.

- `tab` / `shift-tab` (or `down` / `up`) move between fields. `enter` on a field moves to the next field. `enter` on `Test and save` starts the test. `enter` on `Quit` exits.
- In a text field, type or paste to add text, `backspace` removes one character, and `ctrl-u` clears the field. A paste puts a space for each line break (Bottom line, Text fields).
- On `Token source`, `left` / `right` (or `h` / `l`, `space`) change the source. The last field is `Key file:`, `Env var:` (default `SLURM_JWT`) or `Token:`.
- The token source starts on `Env var` when the env var is set, and on `Key file` when it is not.
- The test sends `GET /slurm/v0.0.45/ping` with the Token. A failure shows its error under the form, and the form stays open.
- Each field gets the same checks as the config file (ADR 0002 for the key file, the URL rules in Config). An error starts with the field name, for example `URL: http://slurm.example:6820: http is allowed only to a loopback host`. A Context name that is already in the config file is refused.
- After a successful test with a key file or env var, slurmtui adds the Context to `config.yaml` and opens the Overview. It creates the directory with mode 0700 and the file with mode 0600.
- With Paste, the token field shows only `[hidden, N characters]`. After a successful test, slurmtui opens the Overview and saves nothing. The form says "A pasted token is used for this session only."
- `Quit` or `ctrl-c` exits with code 0.

## Keymaps

A keymap gives the keys of each action. The keys in the other sections of this file are those of the `default` keymap.

- Presets: `default` (k9s keys) and `emacs`. The emacs preset follows the read-only list modes of emacs (dired, magit, proced): `n`/`p` move, `alt-<`/`alt->` first and last row, `ctrl-v`/`alt-v` page, `ctrl-s` filter, `ctrl-g` back, `s` sort, `g` refresh, `k` cancels a job, `alt-x` opens the `:` prompt. Where emacs has no clear model, it keeps the default letters. It has no `j`, no `k` as up, and no `h`/`l` in dialogs.
- `keymap:` or `--keymap` picks the preset. A preset is a full keymap: it replaces the other preset, it does not add to it.
- `keys:` gives the full key list of an action, in place of the list of the preset. `[]` unbinds the action. Keys are written as the UI shows them: `ctrl-n`, `alt-<`, `shift-tab`, `enter`, `pgdown`, `space`, or one character. There are no key sequences such as `ctrl-x o`. Put a key that YAML reads as a sign in quotes, for example `"?"`.
- An action applies in fixed places. The code sets them; config cannot change them. Each place keeps its own meaning of the action: `quit` quits from a pane but closes help.
- The action names are part of the config, so they never change:

| Action | Places | Does |
|---|---|---|
| `down` `up` | panes, describe and JSON, error pop-up, help, sort picker | Move the cursor or scroll |
| `top` `bottom` | panes, describe and JSON, error pop-up, help, sort picker | First or last row |
| `page-down` `page-up` | panes, describe and JSON, help | One page down or up |
| `open` | panes | Node: its jobs. Job: describe |
| `describe` | panes | Describe |
| `raw-json` | panes | Raw JSON |
| `sort` | panes | Open the sort picker |
| `filter` | panes | Open the filter prompt |
| `other-pane` | panes (Overview only) | Focus the other pane |
| `node-drain` | Nodes pane | Drain, or edit the reason |
| `node-resume` | Nodes pane | Resume |
| `job-cancel` | Jobs pane | Cancel |
| `job-nodes` | Jobs pane | Nodes of the job |
| `back` | all places | Panes: clear the filter, then the scope, then back. Pop-ups and prompts: close, keep, undo or cancel |
| `confirm` | dialogs, error pop-up, sort picker, filter, `:` prompt | Push the button, ok, pick, keep or run |
| `next` `prev` | dialogs | Next or previous field or button |
| `left` `right` | dialogs (not on the text field) | Focus the action or keep button |
| `quit` | panes, describe and JSON, help, sort picker | Panes: quit. Others: back or close |
| `help` | panes, describe and JSON, help | Open help. In help, close it |
| `refresh` | panes, describe and JSON, help | Refresh now |
| `command` | panes, describe and JSON | Open the `:` prompt |

- Fixed keys, in no keymap: `ctrl-c` always quits, in every place. Text-field editing (typing, `backspace`, `ctrl-u`, paste). The setup form keys. The `:` command names.
- A text field takes every printable key and the edit keys `backspace` and `ctrl-u`. In a dialog, these keys go to the text field when it has the focus, before the keymap. The filter and the `:` prompt are always text fields.
- Startup errors, in the format of config errors (Config): an unknown preset, action or key; the same key on two actions whose places overlap, after `keys:` (the error names both actions); a printable key, `backspace` or `ctrl-u` on an action that applies in the filter or the `:` prompt; `ctrl-c` in any list.
- Help and the hints: each preset gives the key text of each Help row and hint, for example `j/k ↑/↓` and `j/k`. When `keys:` changes an action of a row, the row shows generated text: the key lists of its actions joined position by position, with `/` between actions and a space between positions. Arrow keys show as `↑ ↓ ← →`. The hint shows the first position only. When the actions have different numbers of keys, the extra keys show alone. `top: [home]` gives `home/G` in Help.
- Flash text names the first key of the action, for example `· press tab to focus Jobs` or `· ? lists the keys`. When the action has no key, that part is not there.
- The UI does not show the name of the keymap.
- `esc` and `alt-` keys: a terminal sends `alt-x` as ESC and `x`, and `esc` as a lone ESC. When `esc` and an `alt-` key come in one read, for example over a slow SSH link, Bubble Tea reads them as the `alt-` key only, and the `esc` is lost. Keys that you type come in separate reads.

## Config

```yaml
slurmtui:
  refreshRate: 5
  readOnly: false
  keymap: emacs
  keys:
    job-cancel: [ctrl-d]
    describe: []
  contexts:
    prod:
      url: https://slurm.example:6820
      caFile: ~/.config/slurmtui/prod-ca.pem
      user: alice
      keyFile: keys/prod.key
    lab:
      url: http://127.0.0.1:6820
      tokenEnv: SLURM_JWT_LAB
```

- Path: `$XDG_CONFIG_HOME/slurmtui/config.yaml`, override with `SLURMTUI_CONFIG_DIR`. Contexts live here because Slurm has no kubeconfig. Only the setup form writes the file, and only to add a Context (ADR 0004).
- A context has exactly one of `keyFile` or `tokenEnv`.
- `keyFile`: `~` and `~/` expand (`~user` is an error), and relative paths resolve against the config dir. Checks in ADR 0002. `user` is required. The header shows no `Expires:`, because each request gets a new token. When slurmctld refuses the token, the flash says to check the clock and the key.
- `tokenEnv`: names the env var holding a Provided token. slurmtui reads `sun` and `exp` from the token and does not verify the signature. The user is `sun`, so `user` is optional; a `user` or `--user` that differs is a startup error. A value that is not a JWT with `sun` and `exp` is a startup error that names the variable, never the value.
- `url`: `https` is verified against system roots plus `caFile`. There is no skip-verify. `http` is allowed only to a loopback host (`127.0.0.1`, `::1`, `localhost`, for an SSH tunnel). Other schemes and other `http` hosts are a startup error. Redirects are refused: a 3xx reply is an error that names the target, and the token headers do not go to it.
- `caFile`: PEM file with one or more CA certificates, added to the system roots. `~` expanded, relative paths resolve against the config dir. A file that slurmtui cannot read, or that has no PEM certificate, is a startup error.
- Context selection: `--context` selects a context. Without it, `--url` makes a context from the flags, named after the URL host (for example `127.0.0.1:6820`), with the token in `SLURM_JWT`. Without both, a file with one context uses that context, and a file with more than one context is a startup error. `--url` and `--user` replace the values of a selected context.
- No Context selected from the config file: `--url` and `SLURM_JWT` are enough (`--user` is optional, see `tokenEnv`). If one is missing, the setup form opens with the others filled in.
- Config errors start with the file path, the line and the field path, for example `line 7: slurmtui.contexts.prod.password: unknown field`.
- `refreshRate`: whole seconds, at least 2. `-r/--refresh` has priority.
- `keymap`: `default` or `emacs`. No `keymap` is `default`. `--keymap` has priority. `keys`: the overrides of actions (Keymaps). Both are only at the top level, not in a context.
- Flags: `--context` (required when there are several contexts), `-r/--refresh` (whole seconds, at least 2, as in k9s), `--keymap`, `--readonly`, `--write`. `-h/--help` prints the flags and exits with code 0.

## Secrets

- Tokens and the key never appear in output, logs, errors or panics. Errors name the URL, never headers.
- Test fixtures use a fake key.

## Not in v1

Marks and bulk actions, `:ctx` switching, faults-only toggle, skins, aliases, `keyCommand`, logs. Each has a k9s/sofka model to copy later.
