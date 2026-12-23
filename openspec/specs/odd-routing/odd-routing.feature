Feature: ODD routing front door
  The generated leader prompt authorizes first, asks only for genuine decisions,
  classifies size by understanding/risk/resumability, runs small work inline, sends
  large work to the feature route (SDD as a bounded fallback), and delegates only for a named
  reason.

  @happy @security
  Scenario: Read-only request never writes
    Given the user asks "Revisa este PR"
    When the leader handles the request
    Then it answers with findings only
    And it MUST NOT write files, commit, or start an SDD phase

  @happy
  Scenario: Change request is authorized
    Given the user explicitly asks to fix a typo in README.md
    When the leader handles the request
    Then the request is treated as authorizing that change

  @error @security
  Scenario: Destructive action requires a decision
    Given an authorized change that would delete a tracked directory
    When the leader reaches that step
    Then it reports "Needs your decision" and waits
    And it MUST NOT perform the deletion without the user's answer

  @edge
  Scenario: Routine step is not asked
    Given an authorized small edit
    When the leader runs the existing test suite
    Then it does not ask the user for permission to run it

  @edge
  Scenario: File count does not decide size
    Given a well-understood rename touching many files with no behavior change
    When the leader classifies the work
    Then the classification cites understanding, risk and resumability
    And file count is not the stated reason

  @error @security
  Scenario: High-risk work is never classified small
    Given an authorized change to permission or security handling
    When the leader classifies the work
    Then it MUST NOT classify the work as small

  # Requirement: Route by Size
  @happy
  Scenario: Small work runs inline
    Given authorized work classified small
    When the leader routes it
    Then it is done inline without SDD phases or state.yaml
    And its commit body says what changed, why, what was tested and what was not

  @happy
  Scenario: Delegation states its reason
    Given the leader needs an independent check of finished work
    When it delegates
    Then the handoff names "Independent verifier" as the reason

  @edge @security
  Scenario: Unnamed delegation stays inline
    Given no named reason applies to a step
    When the leader decides how to run it
    Then it MUST NOT delegate the step

  @happy
  Scenario: Chat translates public states
    Given a Spanish-speaking user and a pending scope decision
    When the leader reports status in chat
    Then it uses the Spanish equivalent of "Needs your decision"

  @error
  Scenario: Unknown state label is not emitted
    Given rendered CLAUDE.md
    When its public states are read
    Then they are exactly Working, Checking, Ready, Needs your decision

  @happy
  Scenario: Both harnesses render the ODD front door
    Given archon init renders CLAUDE.md and AGENTS.md
    When both are read
    Then each contains the authorization, decision, routing, delegation and state prose
    And neither mandates running archon route

  @edge
  Scenario: Archive-ordering lines survive init
    Given archon init is run with default config
    When the rendered CLAUDE.md and AGENTS.md are read
    Then both contain the single-PR and Feature Branch Chain archive-ordering lines

  @happy
  Scenario: Failing resume test classifies work large
    Given understood, low-risk work whose plan could not be finished from the request plus git diff
    When the leader applies the resume test
    Then the work is classified large

  @happy
  Scenario: Passing resume test allows small
    Given an understood, low-risk typo fix finishable from the request plus git diff
    When the leader applies the resume test
    Then the work is classified small

  @happy
  Scenario: Large work takes the feature route
    Given authorized work classified large with no existing change
    When the leader routes it
    Then it creates openspec/changes/{name}/feature.md and no state.yaml

  @edge
  Scenario: In-flight or requested SDD stays on SDD
    Given large work whose change has a state.yaml, or the user asked for SDD
    When the leader routes it
    Then the existing SDD flow and its gates apply
    And fast is not selected unless the user explicitly asked for it

  @happy
  Scenario: High-risk large work stays on the feature route behind a high-tier review
    Given authorized large work changing permission handling and no state.yaml
    When the leader routes it
    Then it takes the feature route
    And Close requires a passing high-tier archon review verdict

  @security @error
  Scenario: High-risk work cannot close without review
    Given high-risk feature-route work with no passing, unburned high-tier verdict
    When the leader would close the change
    Then it MUST NOT close without a passing verdict or, when no candidate can be frozen, the user's explicit decision

  @happy
  Scenario: Rendered table names a worker per reason
    Given archon init renders CLAUDE.md and AGENTS.md
    When the named-reason table is read
    Then Exploration names archon-explorer, Independent verifier names archon-verifier
    And Parallel writers and Context backstop name archon-writer

  @security @error
  Scenario: Write work is never sent to a read-only worker
    Given a task that edits source files
    When the leader delegates it
    Then it MUST NOT delegate it to archon-explorer or archon-verifier

  @edge
  Scenario: SDD phases keep their phase agents
    Given a change with an existing state.yaml
    When the leader runs its next phase
    Then it delegates to "archon-<phase>" as Rule 3 states

  # Requirement: Autonomy Policy
  @happy
  Scenario: Reviewed work is delivered without asking
    Given an authorized change with passing tests and a passing review
    And .archon/config.yaml has no autonomy section
    When the leader reaches delivery
    Then it pushes the work branch and opens one pull request without asking
    And it reports what changed, why and how it was tested

  @security
  Scenario: Merge always waits for the user
    Given an open pull request with green checks and any value of autonomy.delivery
    When the user has not asked for the merge
    Then the leader MUST NOT merge it

  @security @edge
  Scenario: Unknown delivery value is the most cautious one
    Given .archon/config.yaml sets autonomy.delivery to "merge"
    When the effective delivery mode is read
    Then it is "commit"

  @security @error
  Scenario: Misspelled section is an error
    Given .archon/config.yaml writes "Autonomy:" with delivery "commit"
    When archon loads the configuration
    Then it fails and names the misspelled key

  @edge
  Scenario: Interrupted delivery resumes
    Given a work branch with an archive commit that was never pushed
    When the user asks a new session to continue it and there is no SESSION_STATUS.md
    Then the leader continues at delivery as autonomy.delivery says

  @error
  Scenario: Second review failure pauses the work
    Given a review that failed again after its one correction
    When the leader reads the escalated verdict
    Then it reports "Needs your decision" and does not deliver
