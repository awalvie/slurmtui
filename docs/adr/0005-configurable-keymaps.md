# Keymaps are a preset plus overrides of single actions

Users pick a preset (`default` or `emacs`) with `keymap:` or `--keymap`, and replace the key list of single actions with `keys:`. A preset is a full keymap, so an emacs user does not get the default keys mixed in, and a user with one change writes one line. Each preset gives the key text of its Help rows and hints; a row that an override changes shows generated text, so curated text never shows keys that are not bound.

- Action names (`down`, `job-cancel`, …) are part of the config from this change on. Do not rename them. The places of each action are set in the code, so a config cannot make a key do a pane action in a dialog.
- The checks run at start and stop slurmtui with the line and field: the same key on two actions whose places overlap, a printable key on an action of the filter or `:` prompt, `ctrl-c`, an unknown action or key.

## Considered options

- **Key sequences** (prefix keys such as `ctrl-x o`). Left out. They need a pending state, a rule for what the screen shows while it waits, and a rule for cancel. The emacs preset would use them only for `ctrl-x o` and `ctrl-x ctrl-c`, and `tab` and `q` already do those.
- **Configurable text-field keys** (readline keys in the filter, the `:` prompt and dialog fields). Left out. Editing keys with a cursor will come as one change for all users, not as a keymap option. So no preset binds `ctrl-a` `ctrl-e` `ctrl-b` `ctrl-f` `ctrl-k` `ctrl-w` `alt-b` `alt-f` in those places, and `ctrl-c` and the setup form keys stay fixed.
- **A keymap for each context**, and the keymap name in the header. Left out: the keys belong to the user, not to the cluster.
