package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RefreshDuringCommitDrag = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Refreshing preserves a commit drag until its branch marker rows change",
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
			ClickAndHold(1, 0).
			MouseMove(1, 1).
			Lines(
				Contains("commit-03").IsSelected(),
				Contains("commit-02"),
				Contains("drop here"),
				Contains("─ branch-a"),
				Contains("─ master"),
				Contains("commit-01"),
			).
			MouseMove(1, 4)

		t.RefreshInBackground()
		t.Views().Commits().Lines(
			Contains("commit-03").IsSelected(),
			Contains("commit-02"),
			Contains("─ branch-a"),
			Contains("─ master"),
			Contains("drop here"),
			Contains("commit-01"),
		)

		t.Shell().RunCommand([]string{"git", "branch", "-D", "branch-a"})
		t.RefreshInBackground()
		t.Views().Commits().MouseRelease().Lines(
			Contains("commit-03").IsSelected(),
			Contains("commit-02"),
			Contains("commit-01"),
		)
		t.Git().BranchNamesAt("HEAD~2", []string{"master"})
	},
})
