Feature: Dynamic Scaling Integration
  As a user of the Ethereum monitoring service
  I want the system to automatically scale based on load
  So that the service can handle varying workloads efficiently

  Background:
    Given the Ethereum monitoring service is running
    And the system is configured for dynamic scaling

  Scenario: System automatically scales up during high load
    Given the system is monitoring the blockchain
    And the current load is moderate
    When the load increases significantly
    Then the system should automatically scale up processors
    And the system should maintain good performance
    And I should continue receiving notifications without delay

  Scenario: System automatically scales down during low load
    Given the system is monitoring the blockchain
    And the current load is high
    When the load decreases
    Then the system should automatically scale down processors
    And the system should maintain good performance
    And I should continue receiving notifications

  Scenario: System handles rapid load changes
    Given the system is monitoring the blockchain
    And the load changes rapidly
    When the load increases and decreases quickly
    Then the system should adapt quickly to load changes
    And the system should maintain stable performance
    And I should continue receiving notifications consistently

  Scenario: System respects scaling limits
    Given the system is monitoring the blockchain
    And scaling limits are configured
    When the load increases beyond normal levels
    Then the system should scale up to the maximum allowed
    And the system should maintain performance within limits
    And I should continue receiving notifications

  Scenario: System maintains performance during scaling
    Given the system is monitoring the blockchain
    And the system is actively scaling
    When processors are being added or removed
    Then the system should maintain good performance
    And the system should not interrupt ongoing processing
    And I should not miss any relevant transactions

  Scenario: System efficiently handles 500,000 addresses with scaling
    Given the system is monitoring the blockchain
    And 500,000 addresses are being monitored
    When the system processes blocks with varying transaction volumes
    Then the system should scale appropriately
    And the system should handle all addresses efficiently
    And I should receive notifications for all relevant transactions

  Scenario: System provides scaling visibility
    Given the system is monitoring the blockchain
    And the system is actively scaling
    When I request scaling information
    Then I should see current processor count
    And I should see scaling metrics
    And I should see performance impact information