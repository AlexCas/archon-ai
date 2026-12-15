Feature: OpenCode phase writers (odd-agents delta)
  Role workers join the opencode.json merge, no-op condition and determinism.

  Scenario: Init writes a subagent per resolvable phase
    Given an opencode project with models.default set and models.phases.spec set
    When the user runs "archon init --agent opencode"
    Then "opencode.json" has an "agent.archon-<phase>" for every phase ResolvePhaseModels returns
    And "agent.archon-judge" is written because judge resolves via default

  @edge
  Scenario: A phase with no resolvable model is omitted
    Given an opencode project with models.leader set but models.default, all models.phases and all models.roles empty
    When the user runs "archon init --agent opencode"
    Then no "agent.archon-<phase>" subagent is written
    And "agent.archon-leader" is written

  @security @edge
  Scenario: Leader model never feeds phase agents
    Given only models.leader is set
    When init writes the opencode agents
    Then no archon-<phase> or archon-<role> agent MUST be written with the leader model

  Scenario: Subagent model matches the resolved FullID
    Given models.phases.spec is provider "opencode" model "deepseek-v4-pro"
    When init writes the opencode agents
    Then "agent.archon-spec.model" equals "opencode/deepseek-v4-pro"

  @edge
  Scenario: Phase falls back to default model
    Given models.phases.tasks and models.roles.writer are empty and models.default is provider "anthropic" model "claude-sonnet-4-6"
    When init writes the opencode agents
    Then "agent.archon-tasks.model" equals "anthropic/claude-sonnet-4-6"

  @edge
  Scenario: Phase falls back to its role model
    Given models.phases.tasks is empty and models.roles.writer is "opencode/deepseek-v4-pro"
    When init writes the opencode agents
    Then "agent.archon-tasks.model" equals "opencode/deepseek-v4-pro"

  @security @edge
  Scenario: Phase-only config keeps phase models unchanged
    Given models.phases set for every phase and no models.roles
    When init writes the opencode agents
    Then no "agent.archon-<phase>.model" MUST differ from the output before roles existed

  @error
  Scenario: Nothing configured writes nothing
    Given an opencode project with empty leader, empty default, all phases and all roles empty
    When the user runs "archon init --agent opencode"
    Then no "opencode.json" or ".opencode/archon/" file is created or modified

  @edge
  Scenario: Phases set but empty leader still writes subagents
    Given an opencode project with empty leader and models.default set
    When the user runs "archon init --agent opencode"
    Then "opencode.json" is written with the resolvable phase subagents and role workers
    And no "agent.archon-leader" entry is written

  @security @error
  Scenario: Non-opencode agent never writes opencode files
    Given a claude project with every role resolved
    When the user runs "archon init --agent claude"
    Then "opencode.json" and ".opencode/archon/" MUST NOT be created or modified

  @edge
  Scenario: Re-run is byte-identical and preserves user agents
    Given an opencode.json with an unrelated user agent and archon agents already written
    When init runs again with the same configuration
    Then the resulting opencode.json and worker prompt files are byte-identical to the previous run
    And the pre-existing user agent and top-level keys are unchanged

  @security @edge
  Scenario: User agent with a worker-like name is untouched
    Given opencode.json has a user agent "my-explorer"
    When init writes the opencode agents
    Then "agent.my-explorer" MUST NOT be modified or removed
