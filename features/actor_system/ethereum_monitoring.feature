Feature: Ethereum Monitoring Service - User Scenarios
  As a blockchain monitoring service user
  I want to monitor Ethereum transactions for my addresses
  So that I can track relevant transactions and receive notifications

  Background:
    Given the Ethereum monitoring service is configured with:
      | RPC URL | https://eth-mainnet.g.alchemy.com/v2/demo |
      | Start Block | 18000000 |
      | Batch Size | 5 |
      | Concurrency | 3 |
      | Block Delay | 2000 |

  Scenario: User can monitor their Ethereum addresses
    Given the Ethereum monitoring service is running
    When I add my addresses to monitor:
      | User ID | Address |
      | user_1 | 0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6 |
      | user_2 | 0x8ba1f109551bD432803012645Hac136c |
      | user_3 | 0x1234567890123456789012345678901234567890 |
    Then I should be able to monitor 3 addresses
    And the service should track all my addresses

  Scenario: User receives notifications for relevant transactions
    Given the Ethereum monitoring service is running
    And I have added my addresses to monitor
    When a block contains transactions involving my addresses
    Then I should receive notifications for those transactions
    And the transactions should include user ID, from, to, amount, hash, and block number

  Scenario: User can monitor large numbers of addresses efficiently
    Given the Ethereum monitoring service is running
    When I add 1000 addresses to monitor
    Then the service should handle all addresses efficiently
    And the system should remain responsive
    And I should receive notifications for relevant transactions

  Scenario: User can configure monitoring parameters
    Given the Ethereum monitoring service is running
    When I configure the monitoring parameters:
      | Parameter | Value |
      | Batch Size | 10 |
      | Concurrency | 5 |
      | Block Delay | 1000 |
    Then the service should use the new monitoring configuration
    And the monitoring should continue with the new settings

  Scenario: User can get real-time monitoring status
    Given the Ethereum monitoring service is running
    And I have added addresses to monitor
    When I request the monitoring status
    Then I should see:
      | Metric | Description |
      | Total Addresses | Number of addresses being monitored |
      | Processed Blocks | Number of blocks processed |
      | Relevant Transactions | Number of transactions involving my addresses |
      | System Status | Whether the service is running normally |
      | uptime | number |

  Scenario: Service handles configuration changes
    Given the Ethereum monitoring service is running
    When I update the configuration with:
      | Field | Value |
      | concurrency | 5 |
      | batch_size | 10 |
    Then the service should apply the new configuration
    And the transaction processor count should be 5
    And the batch size should be 10
