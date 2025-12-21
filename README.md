```
export L2_WEB3_RPC_URL="http://18.190.161.56:9650/ext/bc/C/rpc"
export MASTER_WALLET_ADDRESS="0x8db97C7cEcE249c2b98bDC0226Cc4C2A57BF52FC"
export MASTER_WALLET_PRIVATE_KEY="0x56289e99c94b6912bfc12adc093c9b51124f0dc54ac7a766b2bc5ccf558d8027"
export MYSQL_DSN="root:@tcp(127.0.0.1:3306)/stress_test_db?charset=utf8mb4&parseTime=True&loc=Local"
```

./bench-mark-test/benchmark_suite.py

```
# --- ⚙️ CONFIGURATION ⚙️ ---
If testing remotely, change 127.0.0.1 to your Server IP
NODE_URL = "http://18.190.161.56:9650/ext/bc/C/rpc"
WRK_DURATION = "110s"      # How long to burst fire
BATCH_SIZE = 10          # MUST match your attack.lua
WRK_THREADS = "2"        # CPU threads for wrk (match your cores)
WRK_CONNS = "10"         # Open connections
# ---------------------------
```

./bench-mark-test/attack.lua
```
-- CONFIGURATION
local BATCH_SIZE = 10  -- Sends 10 txs per HTTP request. Crucial for high TPS.
```

Stress Test Tool - Usage Guide 

Prerequisites
Go 1.20+ installed (https://go.dev/dl/)
MySQL server running (for storing transactions)
Access to an Ethereum-compatible node (RPC endpoint)
jq (for JSON processing, optional)
just (optional, for build automation)
Clone and Build

git clone <your-repo-url>
cd stress-test
go mod tidy
just build

MySQL Setup
Create a database for the stress test:

mysql -u root -p
CREATE DATABASE stress_test_db;
exit

Configure Database and Node
Edit or create a config file if needed (see config.go for structure), or use environment variables:

export STRESS_TEST_DB_DSN="user:password@tcp(localhost:3306)/stress_test_db"
export STRESS_TEST_ETH_RPC_URL="http://localhost:8545"

Initialize Database
./bin/stress-test init-db

Fund Wallets
./bin/stress-test fund-eth --count 5000 --amount 1000000000000000000

This will create and fund 5000 wallets with 1 ETH each (adjust as needed).

Generate Transactions
./bin/stress-test generate-txs --count 50000 --concurrency 50 --min-amount 0.000000000000000001 --max-amount 0.000000000000001 --contention random

--count: number of transactions to generate
--concurrency: number of parallel workers
--min-amount, --max-amount: ETH range per tx
--contention: random

Export Transactions
./bin/stress-test export-txs --output vanilla-workload-50k.jsonl --status pending

This will export all pending transactions to a JSONL file.


Check Node Nonce
To check the current pending nonce for an address:

curl -s -X POST -H "Content-Type: application/json" --data '{"jsonrpc":"2.0","method":"eth_getTransactionCount","params":["0xADDRESS", "pending"],"id":1}' http://localhost:8545

Replace 0xADDRESS and the RPC URL as needed.

Troubleshooting
If you see "already known" or "nonce too low" errors, clear the mempool by restarting your node.
Make sure gas prices and nonces are unique and correct.
Check the database for duplicate or stuck transactions.
Clean Up
To remove all transactions from the database:

mysql -u root -p -e "DELETE FROM signed_transactions;" stress_test_db


Bench-Mark Test Suite Usage

After exporting transactions (vanilla-workload-50k.jsonl), you can use the bench-mark-test suite for further testing and benchmarking. Here’s how to use the scripts in the bench-mark-test directory:

Prerequisites
Python 3.8+ installed
Lua (for attack.lua, if using wrk or similar tools)

jq (optional, for JSON processing)

Files Overview
benchmark_suite.py: Main Python script for running benchmark tests
attack.lua: Lua script for HTTP load testing (used with wrk or similar)
clean_workload.py: Cleans or filters exported workload files
preflight_check.py: Checks prerequisites and environment before running benchmarks
Preflight Check
Run the preflight check to ensure your environment is ready:

python3 preflight_check.py

Clean Workload for the generated transactions 
If you need to filter or clean the exported transactions file, edit the path in the file:
python3 ./clean_workload.py

This will output a cleaned workload file, especially if youve edited the script for specific path for vanilla-workload-50k.jsonl

Run Benchmark Suite
To run the main benchmark tests:

python3 benchmark_suite.py
 
Adjust the parameters as needed for your test.

Results
Check the output of the scripts for performance metrics, error rates, and other relevant statistics.

Notes
Always ensure your node and database are running before starting benchmarks.
You may need to adjust script parameters based on your hardware and network setup.
For help with any script, use the -h or --help flag (if implemented).
End of Bench-Mark Test Suite Guide