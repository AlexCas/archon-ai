Feature: Route by size with high-risk work on the feature route (odd-review delta)
  High-risk large work stays on the feature route behind a high-tier archon review.

  # Requirement: Route by Size
  @happy
  Scenario: Small work runs inline
    Given authorized work classified small
    When the leader routes it
    Then it is done inline without SDD phases or state.yaml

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
    Then it MUST NOT close without a passing verdict or, under D14, the user's explicit decision
