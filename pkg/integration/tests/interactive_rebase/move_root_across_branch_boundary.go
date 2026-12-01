package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveRootAcrossBranchBoundary = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Moving the root commit past its branch markers keeps the root and its branches in place",
	GitVersion:  AtLeast("2.38.0"),
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.MainBranches = []string{"absent-main"}
		config.GetUserConfig().Git.Log.ShowGraph = "never"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(1).
			NewBranch("branch-a").
			NewBranch("current").
			CreateNCommitsStartingAt(2, 2).
			SetConfig("rebase.updateRefs", "true")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			NavigateToLine(Contains("commit-01")).
			ClickAndHold(1, 2).
			MouseMove(1, 1).
			Lines(
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("─ branch-a"),
				Contains("─ master"),
				Contains("commit-01").IsSelected(),
			).
			MouseRelease().
			Lines(
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-01").IsSelected(),
			)
		t.Git().BranchNamesAt("HEAD~2", []string{"branch-a", "master"})

		t.Views().Commits().
			ClickAndHold(1, 2).
			MouseMove(1, 1).
			Lines(
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("─ branch-a"),
				Contains("─ master"),
				Contains("commit-01").IsSelected(),
			).
			MouseMove(1, 4).
			Lines(
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("─ branch-a"),
				Contains("─ master"),
				Contains("commit-01").IsSelected(),
			).
			MouseRelease().
			Press(keys.Commits.MoveUpCommit).
			Lines(
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-01").IsSelected(),
			)

		t.Git().BranchNamesAt("HEAD~2", []string{"branch-a", "master"})
	},
})
