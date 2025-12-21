import time
import requests
import statistics
import subprocess

# --- CONFIG ---
NODE_URL = "http://18.190.161.56:9652/ext/bc/C/rpc"
# A simple raw transaction (signed nonce 0) just for timing purposes
# (This hash doesn't matter, we just want to see how fast the node rejects or accepts it)
TEST_TX = "0xf86180850525dbd38082520894000000000000000000000000000000000000000000801ca05b637042858f6236317424694469022469022469022469022469022469022469a05b637042858f6236317424694469022469022469022469022469022469022469"
# --------------

def measure_ping(url):
    print("📡 Measuring Network Latency...")
    # Extract IP/Domain from URL
    host = url.split("//")[-1].split(":")[0]
    try:
        # Send 5 pings
        res = subprocess.run(["ping", "-c", "5", host], capture_output=True, text=True)
        if res.returncode != 0:
            print("❌ Ping failed. Is the server reachable?")
            return None
        
        # Extract avg time (e.g., min/avg/max/stddev = 20.1/22.4/...)
        for line in res.stdout.split("\n"):
            if "round-trip" in line:
                avg_ms = float(line.split("/")[4])
                print(f"   ✅ Average Ping: {avg_ms:.2f} ms")
                return avg_ms
    except Exception as e:
        print(f"❌ Error pinging: {e}")
    return None

def measure_rpc_processing():
    print("⏱️  Measuring Node Processing Speed...")
    times = []
    
    payload = {
        "jsonrpc":"2.0",
        "method":"eth_sendRawTransaction",
        "params":[TEST_TX],
        "id":1
    }

    # Send 10 sequential requests to see how fast the CPU handles one item
    for i in range(10):
        start = time.time()
        try:
            requests.post(NODE_URL, json=payload, timeout=5)
            end = time.time()
            times.append((end - start) * 1000) # Convert to ms
        except:
            print("   ⚠️ Request timed out")

    if not times: return None
    
    avg_proc = statistics.mean(times)
    print(f"   ✅ Avg API Response Time: {avg_proc:.2f} ms")
    return avg_proc

def calculate_limits(ping_ms, proc_ms):
    print("\n🧮 CALCULATING SAFE LIMITS...")
    
    # 1. Theoretical Max Requests Per Second (Sequential)
    # If one req takes 100ms, you can do 10 reqs/sec per connection
    reqs_per_conn = 1000 / proc_ms
    
    # 2. Recommended Batch Size
    # If the network is slow (>100ms ping), keep batches small
    if ping_ms > 100:
        rec_batch = 10
        print("   👉 High Latency detected. Using small batches.")
    else:
        rec_batch = 30
        print("   👉 Low Latency detected. Batches can be larger.")

    # 3. Recommended Connections
    # We want to target ~150 TPS total (The Safe Limit)
    # Formula: Conns * (Reqs_Per_Conn) * Batch = Target_TPS
    # Target_TPS / (Reqs_Per_Conn * Batch) = Conns
    
    txs_per_sec_per_conn = reqs_per_conn * rec_batch
    rec_conns = int(150 / txs_per_sec_per_conn)
    
    # Safety bounds
    if rec_conns < 2: rec_conns = 2
    if rec_conns > 20: rec_conns = 20 # Cap at 20 to save P2P layer

    print("-" * 40)
    print(f"   🚀 RECOMMENDED CONFIGURATION")
    print(f"      BATCH_SIZE  = {rec_batch}")
    print(f"      WRK_CONNS   = {rec_conns}")
    print(f"      WRK_THREADS = 1 or 2")
    print("-" * 40)
    print(f"   This aims for ~150 TPS. Use these numbers in your scripts.")

# --- MAIN ---
ping = measure_ping(NODE_URL)
if ping:
    proc = measure_rpc_processing()
    if proc:
        calculate_limits(ping, proc)