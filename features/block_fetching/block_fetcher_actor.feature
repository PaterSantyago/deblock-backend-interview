Feature: Block Fetching Integration
  As a user of the Ethereum monitoring service
  I want the system to continuously fetch new blocks
  So that I can monitor transactions in real-time

  Background:
    Given the Ethereum monitoring service is running
    And the system is connected to the Ethereum network

  Scenario: System continuously fetches new blocks
    Given the system is monitoring the blockchain
    When new blocks are available
    Then the system should fetch the new blocks
    And the blocks should be processed for relevant transactions
    And I should receive notifications for any relevant transactions

  Scenario: System handles network connectivity issues
    Given the system is monitoring the blockchain
    When the network connection becomes unstable
    Then the system should retry fetching blocks
    And the system should continue monitoring when connection is restored
    And I should not miss any relevant transactions

  Scenario: System handles high block volumes efficiently
    Given the system is monitoring the blockchain
    When there are many new blocks to process
    Then the system should process all blocks efficiently
    And the system should remain responsive
    And I should receive notifications for all relevant transactions

  Scenario: System recovers from temporary failures
    Given the system is monitoring the blockchain
    When the Ethereum RPC temporarily fails
    Then the system should retry the connection
    And the system should resume monitoring when the RPC is available
    And I should continue receiving notifications

  Scenario: System maintains data consistency during failures
    Given the system is monitoring the blockchain
    When the system encounters a temporary error
    Then the system should not lose any block data
    And the system should continue from where it left off
    And I should receive all relevant transaction notifications

  Scenario: System processes blocks in batches for efficiency
    Given the system is monitoring the blockchain
    And the batch size is configured for optimal performance
    When new blocks are available
    Then the system should fetch blocks in batches
    And the system should process all blocks without missing any
    And I should receive notifications for all relevant transactions

  Scenario: System respects rate limits to avoid overwhelming the network
    Given the system is monitoring the blockchain
    And rate limiting is configured
    When the system fetches blocks
    Then the system should respect the rate limits
    And the system should not overwhelm the Ethereum network
    And the monitoring should continue smoothly