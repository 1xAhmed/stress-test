import time
import subprocess
import requests
import sys
import re
import statistics

# --- ⚙️ CONFIGURATION ⚙️ ---
# If testing remotely, change 127.0.0.1 to your Server IP
NODE_URL = "http://18.190.161.56:9650/ext/bc/C/rpc"
WRK_DURATION = "110s"      # How long to burst fire
BATCH_SIZE = 10          # MUST match your attack.lua
WRK_THREADS = "2"        # CPU threads for wrk (match your cores)
WRK_CONNS = "10"         # Open connections
# ---------------------------

def rpc(method, params=[]):
    try:
        payload = {"jsonrpc":"2.0","method":method,"params":params,"id":1}
        response = requests.post(NODE_URL, json=payload, timeout=5).json()
        return response.get('result')
    except Exception as e:
        return None

def get_status():
    # Get Block Height
    h_hex = rpc("eth_blockNumber")
    if not h_hex: return 0, 0
    h = int(h_hex, 16)
    
    # FIX: Use ONLY the standard method to avoid log spam
    pending = 0
    p_hex = rpc("eth_getBlockTransactionCountByNumber", ["pending"])
    if p_hex: 
        pending = int(p_hex, 16)
        
    return h, pending

print("\n🚀 STARTING PRODUCTION BENCHMARK...")
print(f"   Target: {NODE_URL}")

# 1. SNAPSHOT START STATE
print("📸 [1/3] Snapshotting Chain State...")
start_block, _ = get_status()
start_time = time.time()
print(f"   Start Block: {start_block}")

# 2. FIRE THE CANNON (WRK)
print(f"🔥 [2/3] Launching Attack ({WRK_DURATION})...")
try:
    # Run wrk and capture output
    result = subprocess.run(
        ["wrk", "-t", WRK_THREADS, "-c", WRK_CONNS, "-d", WRK_DURATION, "-s", "attack.lua", NODE_URL],
        capture_output=True, text=True
    )
    # Parse Ingress Rate from wrk output
    ingress_rps = 0
    for line in result.stdout.split('\n'):
        if "Requests/sec:" in line:
            ingress_rps = float(re.findall(r"Requests/sec:\s+(\d+\.?\d*)", line)[0])
    
    # Show how much data we threw at the server
    print(f"   Cannon Finished. Ingress Rate: {ingress_rps * BATCH_SIZE:,.0f} txs/sec")

except FileNotFoundError:
    print("❌ Error: 'wrk' not found. Install it first (sudo apt install wrk).")
    sys.exit()

# 3. MONITOR FINALITY (TTS)
print("⏳ [3/3] Waiting for Finality (Mempool Drain)...")
waiting = True
peak_pending = 0

while waiting:
    curr_block, pending = get_status()
    if pending > peak_pending: peak_pending = pending
    
    sys.stdout.write(f"\r   Block: {curr_block} | Pending: {pending} | Peak: {peak_pending}    ")
    sys.stdout.flush()
    
    # Stop condition: Mempool empty AND we moved at least 1 block
    if pending == 0 and curr_block > start_block:
        # Double check debounce (wait 1s to be sure)
        time.sleep(1)
        _, p2 = get_status()
        if p2 == 0: waiting = False
    
    time.sleep(0.5)

end_time = time.time()
end_block, _ = get_status()
print(f"\n   Finalized at Block {end_block}")

# 4. CALCULATE FULL METRICS
print("\n📊 CALCULATING FINAL REPORT...")
total_time = end_time - start_time
total_txs = 0
block_times = []

# FIX: Get timestamp of start block to initialize diff calculation correctly
start_blk_data = rpc("eth_getBlockByNumber", [hex(start_block), False])
prev_ts = int(start_blk_data['timestamp'], 16) if start_blk_data else 0

# Scan every block to count confirmed transactions
for b in range(start_block + 1, end_block + 1):
    blk = rpc("eth_getBlockByNumber", [hex(b), False])
    if blk:
        # Count Txs
        total_txs += len(blk['transactions'])
        
        # Calculate Time Diff
        ts = int(blk['timestamp'], 16)
        if prev_ts > 0:
            diff = ts - prev_ts
            block_times.append(diff)
        prev_ts = ts

# Math safeguards
avg_block_time = statistics.mean(block_times) if block_times else 0
real_tps = total_txs / total_time if total_time > 0 else 0
block_span = end_block - start_block
avg_tx_block = total_txs / block_span if block_span > 0 else 0

print("="*40)
print("      🏆 BENCHMARK RESULTS 🏆")
print("="*40)
print(f"⏱️  Total Time (TTS):     {total_time:.2f}s")
print(f"📦  Total Blocks:         {block_span}")
print(f"✅  Total Confirmed Txs:  {total_txs:,}")
print("-" * 40)
print(f"⚡  REAL ON-CHAIN TPS:    {real_tps:,.2f}")
print(f"⏱️  Avg Block Time:       {avg_block_time:.2f}s")
print(f"📈  Avg Txs/Block:        {avg_tx_block:,.0f}")
print("="*40)

if real_tps > 50000:
    print("✅ STATUS: HIGH PERFORMANCE (FAFO ACTIVE)")
else:
    print("⚠️ STATUS: STANDARD PERFORMANCE (VANILLA)")
