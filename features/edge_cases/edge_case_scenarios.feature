Feature: Edge Case Scenarios
  As a user of the Ethereum monitoring service
  I want the system to handle edge cases gracefully
  So that the service remains reliable under all conditions

  Background:
    Given the Ethereum monitoring service is running
    And I have added my addresses to monitor

  Scenario: Service handles empty blocks
    Given the system is monitoring the blockchain
    When a block contains no transactions
    Then the system should process the block successfully
    And the system should not crash or stop monitoring
    And I should not receive any transaction notifications

  Scenario: Service handles blocks with maximum transaction count
    Given the system is monitoring the blockchain
    When a block contains the maximum number of transactions
    Then the system should process all transactions efficiently
    And the system should remain responsive
    And I should receive notifications for all relevant transactions

  Scenario: Service handles malformed transaction data
    Given the system is monitoring the blockchain
    When a block contains malformed transaction data
    Then the system should log the error and continue
    And the system should not crash or stop monitoring
    And I should continue receiving notifications for valid transactions

  Scenario: Service handles network timeouts
    Given the system is monitoring the blockchain
    When the network connection times out
    Then the system should retry the connection
    And the system should resume monitoring when connection is restored
    And I should not miss any relevant transactions

  Scenario: Service handles invalid address formats
    Given the Ethereum monitoring service is running
    When I try to add an invalid address format
    Then the system should reject the invalid address
    And the system should continue monitoring valid addresses
    And I should receive an error message

  Scenario: Service handles duplicate addresses
    Given the Ethereum monitoring service is running
    When I add the same address multiple times
    Then the system should handle duplicates gracefully
    And the system should not crash or stop monitoring
    And I should receive notifications for transactions involving that address

  Scenario: Service handles very large transaction values
    Given the system is monitoring the blockchain
    When a transaction has a very large value
    Then the system should process the transaction correctly
    And the system should not overflow or crash
    And I should receive a notification with the correct value

  Scenario: Service handles zero-value transactions
    Given the system is monitoring the blockchain
    When a transaction has zero value
    Then the system should process the transaction correctly
    And the system should not crash or stop monitoring
    And I should receive a notification with zero value

  Scenario: Service handles concurrent address additions
    Given the Ethereum monitoring service is running
    When I add multiple addresses simultaneously
    Then the system should handle all additions correctly
    And the system should not lose any addresses
    And I should receive notifications for all addresses

  Scenario: Service handles rapid configuration changes
    Given the Ethereum monitoring service is running
    When I change the configuration rapidly
    Then the system should apply the latest configuration
    And the system should not crash or stop monitoring
    And the system should continue processing with the new settings
