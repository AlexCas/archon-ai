Feature: Fast track entered only on explicit request
  Small work runs inline via odd-routing; the fast track is entered only on explicit
  user request on the SDD route, and its Human Review Gate applies only there.

  @error @security
  Scenario: Small classification does not suggest fast
    Given sdd-explore classifies the change size as small
    And the user has not requested the fast track
    When the orchestrator prepares the track decision
    Then it MUST NOT suggest or select track fast

  @happy
  Scenario: Explicit request selects fast
    Given the user explicitly asks for the fast track on an SDD change
    When explore completes
    Then the orchestrator persists track fast with size small in one complete call

  @edge
  Scenario: Unknown classification defaults to full
    Given sdd-explore cannot classify the change size (unknown)
    When the orchestrator prepares the track decision
    Then the track defaults to full
    And fast is not suggested

  @happy @security
  Scenario: Human Review Gate fires once after spec
    Given a fast change on the SDD route producing a full spec
    When the spec phase completes
    Then the Human Review Gate fires for the spec
    And the orchestrator MUST NOT continue to apply before the user answers it

  @edge
  Scenario: Inline work has no per-artifact gate
    Given authorized small work running inline
    When the work produces an edit
    Then no Human Review Gate question is asked for it
