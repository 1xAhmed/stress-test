import json

INPUT_FILE = "vanilla-workload-50k.jsonl"  # The file you just showed me
OUTPUT_FILE = "ammo_optimized.txt"

print("Cleaning ammo file...")

with open(INPUT_FILE, "r") as fin, open(OUTPUT_FILE, "w") as fout:
    for line in fin:
        if not line.strip(): continue
        try:
            # Parse the line
            tx = json.loads(line)
             # Extract only the raw signed data
            raw_hex = tx["data"]
            # Write it to the new file
            fout.write(raw_hex + "\n")
        except Exception as e:
            print(f"Skipping bad line: {e}")

print(f"Done. Created {OUTPUT_FILE} with raw hex values.")
