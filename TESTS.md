# Test conventions

Every test in this repo follows these conventions. Today that means the Go tests beside each package's code, in its `_test.go` files.

## Conventions

- **Arrange, act, assert:** each test's body has three sections, in this order, each opened by a comment: `// Arrange` sets up what the test needs, `// Act` does the one thing under test, and `// Assert` checks the result.
- **Fake tools:** tests call tools through the fake runner in `toolrun/toolruntest`, which records each tool call and gives set replies, so no git, gitleaks or other tool runs. Only the real runner's own tests run real commands.
- **One act per test:** a test checks one action. Two actions to check are two tests.
- **Gherkin comment:** above each test, a comment says what it checks, one part per line: on a stage's test, first a `// Stage <n>: <name>` line, numbered in the order the stages run, a `// Stage: All` line on the test that checks the stage order, or a `// Failure path` line on a failure path's test; then `// GIVEN`, `// WHEN` and `// THEN`, each followed by an `// AND` line for every extra part.
- **The pipeline's run test:** one test runs the whole pipeline and checks every stage's tool calls in order. A stage gets a test of its own only for a case the run test can't reach, such as the first version or a tool path set in git config.
- **Usage in examples:** each package shows how to use it in `Example` functions in its `example_test.go`, whose `// Output:` lines `go test` checks.

For example:

```go
// GIVEN the latest version tag is "v1.2.3"
// AND the only commit since then is "fix: trim the tool output"
// WHEN NextVersion runs
// THEN the next version is 1.2.4
func TestNextVersionGivesPatchForFix(t *testing.T) {
	// Arrange
	fake := toolruntest.New()
	fake.Reply("git tag --list v* --sort=-v:refname", toolruntest.Reply{Output: "v1.2.3\nv1.2.2\nv1.1.0"})
	fake.Reply("git log --format=%s v1.2.3..HEAD", toolruntest.Reply{Output: "fix: trim the tool output"})

	// Act
	newest, next, err := NextVersion(fake)

	// Assert
	if newest != "v1.2.3" || next != "1.2.4" || err != nil {
		t.Errorf("NextVersion() = %q, %q, %v; want \"v1.2.3\", \"1.2.4\", nil", newest, next, err)
	}
}
```
