package app_test

import (
	"strings"
	"testing"

	"github.com/awalvie/slurmtui/internal/fakeslurm"
	"github.com/awalvie/slurmtui/internal/keymap"
)

const (
	ctrlG = "\x07"
	ctrlS = "\x13"
	ctrlV = "\x16"
	home  = "\x1b[H"
)

// alt gives the bytes of alt and a key: ESC, then the key.
func alt(key string) string {
	return "\x1b" + key
}

// keymapConfig is a config file with the given lines under slurmtui:, from
// line 2, and one context for the URL.
func keymapConfig(url, lines string) string {
	return "slurmtui:\n" + lines + "  contexts:\n    lab:\n      url: " + url + "\n      tokenEnv: SLURM_JWT\n"
}

// knownPresets is the end of the error for an unknown preset.
var knownPresets = "want one of " + strings.Join(keymap.PresetNames(), ", ")

func TestBadKeymapConfigIsAStartupErrorThatNamesTheLineAndField(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		config string
		want   []string
	}{
		{"unknown preset", "  keymap: vi\n", []string{`line 2: slurmtui.keymap: unknown keymap "vi", ` + knownPresets}},
		{"unknown action", "  keys:\n    refresh: [ctrl-r]\n    cancel:\n      - x\n", []string{`line 4: slurmtui.keys.cancel: unknown action "cancel"`}},
		{"key sequence", "  keys:\n    other-pane:\n      - tab\n      - ctrl-x o\n", []string{`line 5: slurmtui.keys.other-pane[1]: unknown key "ctrl-x o"`}},
		{"emacs notation", "  keys:\n    down: [C-n]\n", []string{`line 3: slurmtui.keys.down[0]: unknown key "C-n"`}},
		{"key on two actions", "  keys:\n    describe: [x]\n    raw-json: [y, x]\n", []string{`line 3: slurmtui.keys.describe[0]: key x is on describe and on raw-json, which both apply in panes`}},
		{"key of a preset action", "  keys:\n    refresh: [g, ctrl-r]\n", []string{`line 3: slurmtui.keys.refresh[0]: key g is on refresh and on top, which both apply in panes`}},
		{"printable key in a text field", "  keys:\n    confirm: [enter, space]\n", []string{`line 3: slurmtui.keys.confirm[1]: space types a character in the filter and the command prompt; it cannot be on confirm`}},
		{"ctrl-c", "  keys:\n    quit: [q, ctrl-c]\n", []string{`line 3: slurmtui.keys.quit[1]: ctrl-c always quits; it cannot be on quit`}},
		{"keys not a list", "  keys:\n    describe: d\n", []string{`line 3: slurmtui.keys.describe: must be a list of keys, [] for none`}},
		{"key not text", "  keys:\n    describe: [1]\n", []string{`line 3: slurmtui.keys.describe[0]: must be a key name; put a key such as "?" in quotes`}},
		{"keys in a context", "  contexts:\n    lab:\n      keys: {}\n", []string{`line 4: slurmtui.contexts.lab.keys: unknown field`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stderr := startupError(t, nil, map[string]string{"SLURMTUI_CONFIG_DIR": configDir(t, keymapConfig("http://127.0.0.1:1", tc.config)), "SLURM_JWT": aliceToken})

			wantStderr(t, stderr, tc.want...)
		})
	}
}

func TestUnknownKeymapFlagIsAStartupError(t *testing.T) {
	t.Parallel()
	stderr := startupError(t, []string{"--url", "http://127.0.0.1:1", "--keymap", "vi"}, map[string]string{"SLURM_JWT": aliceToken})

	wantStderr(t, stderr, `--keymap: unknown keymap "vi", `+knownPresets)
}

func TestKeymapFlagNamesAPreset(t *testing.T) {
	t.Parallel()
	cluster := fakeslurm.Start(t, fakeslurm.Cluster{Name: "lamp", Nodes: []fakeslurm.Node{idle("n1")}})

	r := start(t, []string{"--url", cluster.URL, "--keymap", "default"}, map[string]string{"SLURM_JWT": aliceToken})

	r.waitFor("┌ Nodes 1 ")
}

func TestSetupFormKeepsTheKeymapAndUsesIt(t *testing.T) {
	t.Parallel()
	const config = "slurmtui:\n  keymap: default\n  keys:\n    describe: [x]\n"
	cluster := fakeslurm.Start(t, fakeslurm.Cluster{Name: "lamp", Nodes: []fakeslurm.Node{idle("n1")}})
	dir := configDir(t, config)
	r := start(t, []string{"--url", cluster.URL}, map[string]string{"SLURMTUI_CONFIG_DIR": dir, "SLURM_JWT_LAB": aliceToken})
	r.waitFor("Connect to Slurm")

	r.send(clearLine + "lab" + tab + tab + tab + tab + right + tab + clearLine + "SLURM_JWT_LAB" + tab + enter)
	r.waitFor("┌ Nodes 1 ")
	r.waitLoaded()

	if got := readConfig(t, dir); !strings.HasPrefix(got, config+"  contexts:\n    lab:\n") {
		t.Fatalf("config.yaml =\n%s\nwant the keymap fields kept", got)
	}
	r.send("x")
	r.waitFor("┌ Describe")
}

// startWithConfig starts slurmtui on a cluster with a config file that has
// the given lines under slurmtui: and one context for the cluster.
func startWithConfig(t *testing.T, cluster *fakeslurm.Server, lines string, args ...string) *run {
	t.Helper()
	r := start(t, args, map[string]string{"SLURMTUI_CONFIG_DIR": configDir(t, keymapConfig(cluster.URL, lines)), "SLURM_JWT": aliceToken})
	r.waitLoaded()
	return r
}

func TestOverrideMovesAKeyAndHelpShowsTheNewKeys(t *testing.T) {
	t.Parallel()
	cluster := fakeslurm.Start(t, fakeslurm.Cluster{Name: "lamp", Nodes: []fakeslurm.Node{idle("n1"), idle("n2")}})
	r := startWithConfig(t, cluster, "  keys:\n    refresh: [g, ctrl-r]\n    top: [home]\n")
	r.waitSelected("n1")

	cluster.SetNodes([]fakeslurm.Node{idle("n1"), idle("n2"), idle("n3")})
	r.send("g")
	r.waitFor("┌ Nodes 3 ")
	r.send("G")
	r.waitSelected("n3")
	r.send(home)
	r.waitSelected("n1")

	r.send("?")
	r.waitFor("┌ Help ")
	r.waitMatch(`│    g ctrl-r +Refresh now`)
	r.waitMatch(`│    home/G +First or last row`)
	r.waitMatch(`│    j/k/home/G ↓/↑ +Scroll`)
	r.waitMatch(`│    j/k ↑/↓ +Move the cursor`)
}

func TestFlashNamesTheKeysOfTheKeymap(t *testing.T) {
	t.Parallel()
	cluster := fakeslurm.Start(t, fakeslurm.Cluster{Name: "lamp", Nodes: []fakeslurm.Node{idle("n1")}})
	r := startWithConfig(t, cluster, "  keys:\n    back: [ctrl-g]\n    help: []\n")

	r.send(ctrlG)
	r.waitFor("ctrl-g: nothing to clear · no filter and no node scope")
	r.send("\r")
	r.waitFor("Jobs shows n1 only · ctrl-g shows all jobs")
	r.send("x")
	r.waitFor("x does nothing here ")
	if strings.Contains(r.bottomLine(), "lists the keys") {
		t.Fatalf("bottom line = %q, want no help key with help unbound", r.bottomLine())
	}
}

func TestEmacsKeymapWalkthrough(t *testing.T) {
	t.Parallel()
	nodes := manyNodes(60)
	names := nodeNames(nodes)
	cluster := fakeslurm.Start(t, fakeslurm.Cluster{Name: "lamp", Nodes: nodes, Jobs: []fakeslurm.Job{runningJob(1234)}})
	r := startWithConfig(t, cluster, "", "--keymap", "emacs")
	r.waitFor("┌ Nodes 60 ")
	r.waitSelected("n01")

	r.send("n")
	r.waitSelected("n02")
	r.send("p")
	r.waitSelected("n01")
	r.send("j")
	r.waitFor("j does nothing here · ? lists the keys")
	r.send(alt(">"))
	r.waitSelected("n60")
	// The spec's Risk: an alt- key right after esc. esc here has nothing to
	// clear, so it only warns.
	r.send(escKey + alt("<"))
	r.waitSelected("n01")
	page := len(r.table())
	r.send(ctrlV)
	r.waitSelected(names[page])
	r.send(escKey + alt("v"))
	r.waitSelected("n01")

	r.send(ctrlS + "^n0[12] ")
	r.waitFor("┌ Nodes 2 ")
	r.send(ctrlG)
	r.waitFor("┌ Nodes 60 ")

	before := nodeRequests(cluster)
	r.send("g")
	r.waitUntil("a nodes request after g", func() bool { return nodeRequests(cluster) > before })

	r.send(tab)
	r.waitMatch(`k +cancel`)
	r.send("k")
	r.waitFor("Cancel job 1234 on")
	r.send(escKey + alt("x"))
	r.waitGone("Cancel job 1234 on")
	r.waitFor(":█")
	r.send(ctrlG)
	r.waitGone(":█")
	r.send(alt("x"))
	r.waitFor(":█")
	r.send(escKey)
	r.waitGone(":█")
}

// A terminal with the kitty keyboard protocol sends alt-> as the base key `.`
// with shift and alt, and gives `>` as the shifted key. The key is `alt->`, not
// `alt-shift-.`.
func TestAltWithAShiftedKeyFromAKittyTerminal(t *testing.T) {
	t.Parallel()
	cluster := fakeslurm.Start(t, fakeslurm.Cluster{Name: "lamp", Nodes: manyNodes(60)})
	r := startWithConfig(t, cluster, "", "--keymap", "emacs")
	r.waitFor("┌ Nodes 60 ")
	r.waitSelected("n01")

	r.send("\x1b[46:62;4u") // alt-shift-. with shifted key >
	r.waitSelected("n60")
	r.send("\x1b[44:60;4u") // alt-shift-, with shifted key <
	r.waitSelected("n01")
}

func TestKeymapFlagGoesBeforeTheConfigFile(t *testing.T) {
	t.Parallel()
	cluster := fakeslurm.Start(t, fakeslurm.Cluster{Name: "lamp", Nodes: []fakeslurm.Node{idle("n1"), idle("n2")}})
	for _, c := range []struct {
		name string
		args []string
		down string
	}{
		{"file only", nil, "n"},
		{"flag before file", []string{"--keymap", "default"}, "j"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := startWithConfig(t, cluster, "  keymap: emacs\n", c.args...)
			r.waitSelected("n1")

			r.send(c.down)

			r.waitSelected("n2")
		})
	}
}

func TestDialogFieldKeepsItsEditKeysWhenADialogActionHasThem(t *testing.T) {
	t.Parallel()
	cluster := fakeslurm.Start(t, fakeslurm.Cluster{Name: "lamp", Nodes: []fakeslurm.Node{idle("n1")}})
	r := startWithConfig(t, cluster, "  keys:\n    prev: [shift-tab, backspace]\n    next: [tab, ctrl-u]\n")
	r.waitSelected("n1")
	r.send("D")
	r.waitFor("▸ Reason")

	r.send("bad fan" + "\x7f")
	r.waitFor("▸ Reason  bad fa█")
	r.send(clearLine + "x")
	r.waitFor("▸ Reason  x█")
}
