package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveRootRangeAcrossBranchBoundary = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Moving a range containing the root between branch markers keeps the range and branches in place",
	GitVersion:  AtLeast("2.38.0"),
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.MainBranches = []string{"absent-main"}
		config.GetUserConfig().Git.Log.ShowGraph = "never"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(2).
			NewBranch("branch-a").
			NewBranch("current").
			CreateNCommitsStartingAt(1, 3).
			SetConfig("rebase.updateRefs", "true")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			NavigateToLine(Contains("commit-02")).
			Press(keys.Universal.RangeSelectDown).
			ClickAndHold(1, 1).
			MouseMove(1, 0).
			MouseMove(1, 3).
			Lines(
				Contains("commit-03"),
				Contains("─ branch-a"),
				Contains("─ master"),
				Contains("commit-02").IsSelected(),
				Contains("commit-01").IsSelected(),
			).
			MouseRelease().
			Lines(
				Contains("commit-03"),
				Contains("commit-02").IsSelected(),
				Contains("commit-01").IsSelected(),
			)
		t.Git().BranchNamesAt("HEAD~1", []string{"branch-a", "master"})
	},
})
